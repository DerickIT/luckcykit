import { useState, type CSSProperties, type ReactNode } from "react";

import brandMarkFallbackURL from "../../../../assets/app-icon.png";
import { cn } from "@/lib/utils";
import { appearanceBrandMarkURL, appearanceLogoURL, useAppearanceStore } from "@/stores/use-appearance-store";
import type { ThemeName } from "@/stores/use-theme-store";
import { useActiveTheme } from "@/stores/canvas/use-canvas-theme-store";

/** Last-resort mark for the built-in brand when the SVG seal fails to load. */
export const BRAND_MARK_FALLBACK_URL = brandMarkFallbackURL;

type BrandLogoProps = {
    className?: string;
    fallback: ReactNode;
    alt?: string;
    theme?: ThemeName | "auto";
    /** "mark" shows the compact 1:1 brand seal; "logo" shows the full lockup. */
    variant?: "logo" | "mark";
};

export function BrandLogo({ className, fallback, alt = "", theme = "auto", variant = "logo" }: BrandLogoProps) {
    const appearance = useAppearanceStore((state) => state.appearance);
    const currentTheme = useActiveTheme();
    const resolvedTheme = theme === "auto" ? currentTheme : theme;
    const source = variant === "mark" ? appearanceBrandMarkURL(appearance, resolvedTheme) : appearanceLogoURL(appearance, resolvedTheme);
    const customLogo = appearance.logoConfigured || appearance.darkLogoConfigured;
    const [failedSource, setFailedSource] = useState<string | null>(null);
    // A configured custom logo must never fall through to the built-in brand
    // when its file becomes unavailable. Keep its footprint neutral instead.
    if (failedSource === source) return customLogo ? <span className={cn("block", className)} aria-hidden="true" /> : <>{fallback}</>;
    return (
        <img
            src={source}
            alt={alt}
            className={cn("block object-contain", className)}
            draggable={false}
            onError={() => setFailedSource(source)}
        />
    );
}

export function BrandLogoFrame({ className, logoClassName, fallback, alt = "", theme = "auto", variant = "logo" }: BrandLogoProps & { logoClassName?: string }) {
    const frameEnabled = useAppearanceStore((state) => state.appearance.logoFrameEnabled);
    const unframedStyle: CSSProperties | undefined = frameEnabled
        ? undefined
        : {
              background: "transparent",
              borderColor: "transparent",
              borderRadius: 0,
              boxShadow: "none",
              color: "inherit",
          };
    return (
        <span className={cn("brand-logo-frame", className)} data-logo-frame-enabled={frameEnabled} style={unframedStyle}>
            <BrandLogo className={logoClassName} fallback={fallback} alt={alt} theme={theme} variant={variant} />
        </span>
    );
}
