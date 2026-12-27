#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

install_app=false
desktop=true
test_window=false
for option in "$@"; do
    case "$option" in
        --install) install_app=true ;;
        --browser) desktop=false ;;
        --test-window) test_window=true ;;
        *) echo "Usage: $0 [--install] [--browser | --test-window]" >&2; exit 2 ;;
    esac
done

name=fusty-market-analyzer
flags=(-buildvcs=false)
ldflags="-s -w"
if "$desktop"; then
    export CGO_ENABLED=1
    flags+=(-tags=desktop)
    # Prefer system libraries. Also support an existing private WebKitGTK
    # installation, without modifying it or changing the system loader.
    lib="$HOME/.local/opt/webkitgtk-6.0/usr/lib"
    if ! pkg-config --exists webkitgtk-6.0 && [[ -f "$lib/pkgconfig/webkitgtk-6.0.pc" ]]; then
        export PKG_CONFIG_PATH="$lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"
        export CGO_LDFLAGS="-Wl,--disable-new-dtags,-rpath,$lib ${CGO_LDFLAGS:-}"
        export LD_LIBRARY_PATH="$lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
        ldflags+=" -X 'main.webkitLibDir=$lib'"
    fi
    if ! pkg-config --print-errors --exists gtk4 webkitgtk-6.0; then
        echo "Нужны GTK4 и WebKitGTK 6.0. Для сборки без них укажи --browser." >&2
        exit 1
    fi
else
    if "$test_window"; then
        echo "--test-window требует сборку с нативным окном" >&2
        exit 2
    fi
    export CGO_ENABLED=0
fi

go test "${flags[@]}" -count=1 -timeout 90s ./...
go vet "${flags[@]}" ./...
if command -v node >/dev/null; then
    node --check web/app.js
    node --check web/resale.js
    node --check web/manual.js
    node --check web/daynight.js
    node --check web/charts.js
fi
if "$test_window"; then
    if [[ -z "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]]; then
        echo "Для проверки окна нужен дисплей Wayland или X11." >&2
        exit 1
    fi
    dbus-run-session -- go test -buildvcs=false -tags='desktop desktoptest' \
        -run '^TestWindowLifecycle$' -count=1 -timeout 45s -v .
fi
mkdir -p build
go build "${flags[@]}" -trimpath -ldflags="$ldflags" -o "build/$name" .
echo "Собрано $PWD/build/$name"

if "$install_app"; then
    id=io.github.fustis.FustyMarketAnalyzer
    share="${XDG_DATA_HOME:-}"
    [[ "$share" == /* ]] || share="$HOME/.local/share"
    apps="$share/applications"
    icons="$share/icons/hicolor/scalable/apps"
    bin="$HOME/.local/bin/$name"
    mkdir -p "$apps" "$icons" "$(dirname "$bin")"
    stage=$(mktemp "$(dirname "$bin")/.$name.XXXXXX")
    trap 'rm -f -- "$stage"' EXIT
    install -m 0755 "build/$name" "$stage"
    cat > "build/$id.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Fusty's Market Analyzer
Comment=Анализ лотов и истории продаж на аукционе STALZONE
Exec="$bin"
Icon=$id
StartupWMClass=$id
Terminal=false
Categories=Game;
Keywords=STALZONE;STALCRAFT;EXBO;аукцион;рынок;лоты;
EOF
    if command -v desktop-file-validate >/dev/null; then
        desktop-file-validate "build/$id.desktop"
    fi
    mv -fT -- "$stage" "$bin"
    install -m 0644 web/mark.svg "$icons/$id.svg"
    install -m 0644 "build/$id.desktop" "$apps/$id.desktop"
    if command -v update-desktop-database >/dev/null; then
        update-desktop-database "$apps"
    fi
    echo "Установлено $bin"
fi
