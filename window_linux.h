#pragma once

#include <gio/gio.h>

typedef struct {
    int width;
    int height;
    gboolean maximized;
    gboolean closed;
} WindowLayout;

gboolean activate_market_window(void);
gboolean run_market_window(const char *url, const char *title, const char *profile,
                           gboolean minimized, WindowLayout *layout, GCancellable *stop);
