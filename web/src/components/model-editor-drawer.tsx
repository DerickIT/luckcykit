import { Tabs } from "antd";
import { AppDrawer } from "@/components/ui/product/app-drawer";
import type { ReactNode } from "react";
import "./model-editor-drawer.css";

export function ModelEditorDrawer({
    title,
    subtitle,
    open,
    onClose,
    footer,
    activeKey,
    onTabChange,
    items,
    busy = false,
    admin = false,
    size = "min(960px, 100vw)",
    children,
}: {
    title: string;
    subtitle?: string;
    open: boolean;
    onClose: () => void;
    footer: ReactNode;
    activeKey?: string;
    onTabChange?: (key: string) => void;
    items?: Array<{ key: string; label: string; children: ReactNode }>;
    busy?: boolean;
    admin?: boolean;
    size?: string;
    children?: ReactNode | ((tabs: ReactNode) => ReactNode);
}) {
    const tabs = items?.length ? <Tabs activeKey={activeKey} onChange={onTabChange} animated={false} items={items.map((item) => ({ ...item, forceRender: true, children: <div className="model-editor-panel">{item.children}</div> }))} /> : null;
    const content = typeof children === "function" ? children(tabs) : children || tabs;

    return (
        <AppDrawer
            open={open}
            placement="right"
            size={size}
            destroyOnHidden
            rootClassName={`${admin ? "admin-modal-root " : ""}model-editor-drawer`}
            title={
                <div>
                    {title}
                    {subtitle && <p className="model-editor-subtitle">{subtitle}</p>}
                </div>
            }
            mask={{ closable: false }}
            keyboard={!busy}
            closable={!busy}
            onClose={onClose}
            footer={footer}
            flush
            styles={{ body: { minHeight: 0, flex: 1 }, header: { margin: 0 }, footer: { margin: 0 } }}
        >
            {content}
        </AppDrawer>
    );
}
