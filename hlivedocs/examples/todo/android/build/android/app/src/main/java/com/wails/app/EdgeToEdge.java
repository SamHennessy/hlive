package com.wails.app;

import android.app.Activity;
import android.content.res.Configuration;
import android.view.View;
import android.webkit.WebView;

import androidx.core.graphics.Insets;
import androidx.core.view.ViewCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;
import androidx.core.view.WindowInsetsControllerCompat;

import java.util.Locale;

/**
 * Not from Wails, all of this file is HLive's.
 *
 * Why: Android 15 and later draw an app under the system bars and the keyboard, whatever its theme and
 * windowSoftInputMode say. This tells the page how much of it the bars cover, ends the page where the keyboard starts, and
 * keeps the window's color and the icons in the bars right when dark mode is turned on or off.
 *
 * The page's CSS gets --inset-top, --inset-right, --inset-bottom, and --inset-left. They're here because
 * env(safe-area-inset-*) leaves the bars out in the web views of many phones.
 *
 * When to remove it: once Wails' own project makes room for the keyboard, and follows dark mode, on Android 16. The bars
 * then need env(safe-area-inset-*) in the page's CSS instead of --inset-*. build/README.md says how to check.
 */
final class EdgeToEdge {
    private final Activity activity;
    private final WebView webView;
    private final float density;
    private Insets bars = Insets.NONE;

    EdgeToEdge(Activity activity, View container, WebView webView) {
        this.activity = activity;
        this.webView = webView;
        density = activity.getResources().getDisplayMetrics().density;

        WindowCompat.setDecorFitsSystemWindows(activity.getWindow(), false);
        updateColors();
        ViewCompat.setOnApplyWindowInsetsListener(container, this::apply);
    }

    private WindowInsetsCompat apply(View container, WindowInsetsCompat insets) {
        int keyboard = insets.getInsets(WindowInsetsCompat.Type.ime()).bottom;
        container.setPadding(0, 0, 0, keyboard);

        bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() | WindowInsetsCompat.Type.displayCutout());
        if (keyboard > 0) {
            // The page is above the navigation bar as well now
            bars = Insets.of(bars.left, bars.top, bars.right, 0);
        }

        updatePage();

        // The web view would make room for the keyboard too, on some phones
        return new WindowInsetsCompat.Builder(insets).setInsets(WindowInsetsCompat.Type.ime(), Insets.NONE).build();
    }

    /** Call this from onPageCommitVisible, as a new page doesn't have the variables. */
    void updatePage() {
        webView.evaluateJavascript(String.format(Locale.ROOT,
                "for (const [side, size] of Object.entries({top: %.2f, right: %.2f, bottom: %.2f, left: %.2f}))"
                        + " document.documentElement?.style.setProperty(`--inset-${side}`, `${size}px`);",
                bars.top / density, bars.right / density, bars.bottom / density, bars.left / density), null);
    }

    /** Call this from onConfigurationChanged. */
    void updateColors() {
        boolean dark = (activity.getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
                == Configuration.UI_MODE_NIGHT_YES;
        WindowInsetsControllerCompat bars = WindowCompat.getInsetsController(activity.getWindow(), webView);
        bars.setAppearanceLightStatusBars(!dark);
        bars.setAppearanceLightNavigationBars(!dark);

        // It's seen for a moment while the keyboard opens and closes
        activity.getWindow().setBackgroundDrawableResource(R.color.surface);
    }
}
