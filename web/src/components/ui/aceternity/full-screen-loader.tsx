import { useEffect, useState } from "react";

import { BRAND_MARK_FALLBACK_URL, BrandLogo } from "@/components/brand/brand-logo";
import { cn } from "@/lib/utils";

const goodluckFallback = <img src={BRAND_MARK_FALLBACK_URL} alt="好运 TV" className="luckytv-loading-logo-fallback-image" />;
type FullScreenLoaderProps = {
    label?: string;
    detail?: string;
    className?: string;
};

export function FullScreenLoader({ label = "正在恢复工作区", detail = "同步账号、模型和项目数据", className }: FullScreenLoaderProps) {
    return (
        <div
            data-full-screen-loader
            role="status"
            aria-live="polite"
            aria-label={`${label}，${detail}`}
            className={cn("full-screen-loader", className)}
        >
            <BrandLogo className="luckytv-loading-logo" fallback={goodluckFallback} alt="好运 TV" />
        </div>
    );
}

export function WorkspaceRouteLoader({ label = "正在打开页面" }: { label?: string }) {
    const [visible, setVisible] = useState(false);

    useEffect(() => {
        const timer = window.setTimeout(() => setVisible(true), 140);
        return () => window.clearTimeout(timer);
        }, []);

    return (
        <section data-workspace-route-loader className={cn("workspace-route-loader", visible && "is-visible")} role="status" aria-live="polite" aria-label={label}>
            <div className="workspace-route-loader-content">
                <BrandLogo variant="mark" className="luckytv-loading-logo is-compact" fallback={goodluckFallback} alt="好运 TV" />
                <span>{label}</span>
            </div>
        </section>
    );
}