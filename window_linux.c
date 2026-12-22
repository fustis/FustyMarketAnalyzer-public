//go:build desktop && cgo

#include "window_linux.h"
#include "_cgo_export.h"
#include <gtk/gtk.h>
#include <webkit/webkit.h>

#define APP_ID "io.github.fustis.FustyMarketAnalyzer"
#define APP_PATH "/io/github/fustis/FustyMarketAnalyzer"

typedef struct {
    const char *url;
    const char *title;
    const char *profile;
    gboolean minimized;
    WindowLayout *layout;
    GtkWindow *window;
    gboolean failed;
} MarketWindow;

gboolean activate_market_window(void) {
    g_autoptr(GDBusConnection) bus = g_bus_get_sync(G_BUS_TYPE_SESSION, NULL, NULL);
    if (!bus) return FALSE;
    g_autoptr(GVariant) result = g_dbus_connection_call_sync(
        bus, APP_ID, APP_PATH, "org.freedesktop.Application", "Activate",
        g_variant_new("(a{sv})", NULL), NULL, G_DBUS_CALL_FLAGS_NO_AUTO_START,
        1500, NULL, NULL);
    return result != NULL;
}

static gboolean decide_policy(WebKitWebView *view, WebKitPolicyDecision *decision,
                              WebKitPolicyDecisionType type, gpointer data) {
    MarketWindow *state = data;
    if (type == WEBKIT_POLICY_DECISION_TYPE_RESPONSE) return FALSE;
    if (type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION) {
        WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(
            WEBKIT_NAVIGATION_POLICY_DECISION(decision));
        const char *uri = webkit_uri_request_get_uri(webkit_navigation_action_get_request(action));
        if (g_strcmp0(uri, state->url) == 0) return FALSE;
    }
    webkit_policy_decision_ignore(decision);
    return TRUE;
}

static void on_load(WebKitWebView *view, WebKitLoadEvent event, gpointer data) {
    if (event == WEBKIT_LOAD_FINISHED) marketNavigationComplete();
}

static gboolean on_close(GtkWindow *window, gpointer data) {
    MarketWindow *state = data;
    state->layout->maximized = gtk_window_is_maximized(window);
    gtk_window_get_default_size(window, &state->layout->width, &state->layout->height);
    state->layout->closed = TRUE;
    state->window = NULL;
    return FALSE;
}

static void on_web_process_error(WebKitWebView *view, WebKitWebProcessTerminationReason reason,
                                 gpointer data) {
    MarketWindow *state = data;
    if (!state->window) return;
    state->failed = TRUE;
    gtk_window_close(state->window);
}

static void on_activate(GtkApplication *app, gpointer data) {
    MarketWindow *state = data;
    if (state->window) {
        gtk_window_unminimize(state->window);
        gtk_window_present(state->window);
        return;
    }
    GtkWindow *window = GTK_WINDOW(gtk_application_window_new(app));
    state->window = window;
    gtk_window_set_title(window, state->title);
    gtk_window_set_icon_name(window, APP_ID);
    gtk_window_set_default_size(window, state->layout->width, state->layout->height);
    if (state->layout->maximized) gtk_window_maximize(window);

    // Keep localStorage for the last selected lot. All network traffic in
    // this view is for the loopback server, including EXBO key submission.
    g_autofree char *cache = g_build_filename(state->profile, "Cache", NULL);
    g_autoptr(WebKitNetworkSession) session = webkit_network_session_new(state->profile, cache);
    webkit_network_session_set_persistent_credential_storage_enabled(session, FALSE);
    webkit_network_session_set_proxy_settings(session, WEBKIT_NETWORK_PROXY_MODE_NO_PROXY, NULL);
    WebKitWebView *view = g_object_new(WEBKIT_TYPE_WEB_VIEW, "network-session", session, NULL);
    GdkRGBA background = {14.0 / 255, 16.0 / 255, 19.0 / 255, 1};
    webkit_web_view_set_background_color(view, &background);
    g_signal_connect(view, "decide-policy", G_CALLBACK(decide_policy), state);
    g_signal_connect(view, "load-changed", G_CALLBACK(on_load), state);
    g_signal_connect(view, "web-process-terminated", G_CALLBACK(on_web_process_error), state);
    g_signal_connect(window, "close-request", G_CALLBACK(on_close), state);
    gtk_window_set_child(window, GTK_WIDGET(view));
    webkit_web_view_load_uri(view, state->url);
    gtk_window_present(window);
    if (state->minimized) gtk_window_minimize(window);
}

// GCancellable can be triggered from any Go thread. Its source dispatches
// on the GTK thread, just like pressing the window's close button.
static gboolean on_cancel(GCancellable *stop, gpointer data) {
    MarketWindow *state = data;
    if (state->window) gtk_window_close(state->window);
    return G_SOURCE_REMOVE;
}

gboolean run_market_window(const char *url, const char *title, const char *profile,
                           gboolean minimized, WindowLayout *layout, GCancellable *stop) {
    g_set_prgname(APP_ID);
    g_set_application_name(title);
    if (!gtk_init_check()) return FALSE;
    g_autoptr(GtkApplication) app = gtk_application_new(APP_ID, G_APPLICATION_DEFAULT_FLAGS);
    MarketWindow state = {url, title, profile, minimized, layout, NULL, FALSE};
    g_signal_connect(app, "activate", G_CALLBACK(on_activate), &state);
    g_autoptr(GSource) cancel_source = g_cancellable_source_new(stop);
    g_source_set_callback(cancel_source, G_SOURCE_FUNC(on_cancel), &state, NULL);
    g_source_attach(cancel_source, NULL);
    int status = g_application_run(G_APPLICATION(app), 0, NULL);
    g_source_destroy(cancel_source);
    return status == 0 && !state.failed;
}
