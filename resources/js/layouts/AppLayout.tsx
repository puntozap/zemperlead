import { router, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

import ActivityBar from '../components/shell/ActivityBar';
import RightPanel, { useRightTabs, type RightTab } from '../components/shell/RightPanel';
import RightRail from '../components/shell/RightRail';
import SidePanel, { PANEL_DEFAULT } from '../components/shell/SidePanel';
import StatusBar from '../components/shell/StatusBar';
import TitleBar from '../components/shell/TitleBar';
import { useStored } from '../hooks/useStored';
import ThemeStyle from '../components/ThemeStyle';
import { BusyOverlay } from '../components/Busy';
import Toast from '../components/Toast';
import { accentVars } from '../lib/color';
import { findActive, pathOf } from '../lib/menu';
import type { MenuNode, SharedProps } from '../types';

/** The panels start open only where there is room for them. */
const wide = () => window.innerWidth >= 1024;

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage<SharedProps>();
    const user = props.auth.user;
    const path = pathOf(url);
    const { root: current, link } = findActive(props.menu, path);
    const accent = accentVars((link ?? current)?.color ?? props.theme.accent);

    const [leftOpen, setLeftOpen] = useStored('shell.left', wide);
    const [panelWidth, setPanelWidth] = useStored('shell.leftWidth', () => PANEL_DEFAULT);
    const [storedTab, setRightTab] = useStored<RightTab | null>('shell.right', () => null);
    // A tab saved from another company may not exist here (the chat, say).
    const rightTab = useRightTabs().some((tab) => tab.id === storedTab) ? storedTab : null;
    const [selectedId, setSelectedId] = useState<number | null>(current?.id ?? null);

    // Going to a page of another group moves the side panel to that group.
    useEffect(() => {
        if (current) setSelectedId(current.id);
    }, [current?.id]);

    // Where the panel floats over the page, it has done its job once you have picked a window.
    useEffect(() => {
        if (!wide()) setLeftOpen(false);
    }, [path, setLeftOpen]);

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'b') return;

            event.preventDefault();
            if (event.altKey) {
                setRightTab((tab) => (tab ? null : 'company'));
            } else {
                setLeftOpen((open) => !open);
            }
        }

        window.addEventListener('keydown', onKey);

        return () => window.removeEventListener('keydown', onKey);
    }, [setLeftOpen, setRightTab]);

    if (!user) return null;

    const selected = props.menu.find((item) => item.id === selectedId);
    const group = selected && !selected.url && selected.children?.length ? selected : null;
    const showLeft = leftOpen && group !== null;

    function pickGroup(item: MenuNode) {
        const inside = current?.id === item.id;

        if (item.id === selectedId && leftOpen && inside) {
            setLeftOpen(false);
            return;
        }

        setSelectedId(item.id);
        setLeftOpen(true);
        // From another page on a wide screen, the tile goes straight to the group's first window; on a phone it only
        // opens the panel, so you choose.
        const first = item.children?.find((child) => child.url)?.url;
        if (!inside && first && wide()) router.visit(first);
    }

    return (
        <div style={accent} className="flex h-dvh flex-col bg-white text-zinc-900 dark:bg-zinc-900 dark:text-zinc-100">
            <ThemeStyle />
            <Toast />
            <BusyOverlay />
            <TitleBar
                leftOpen={showLeft}
                rightOpen={rightTab !== null}
                onLeft={() => setLeftOpen(!leftOpen)}
                onRight={() => setRightTab(rightTab ? null : 'company')}
            />

            <div className="relative flex min-h-0 flex-1 flex-col-reverse md:flex-row">
                <ActivityBar
                    roots={props.menu}
                    selectedId={selectedId}
                    panelOpen={showLeft}
                    currentId={current?.id ?? null}
                    user={user}
                    onGroup={pickGroup}
                    onLink={(item) => setSelectedId(item.id)}
                />

                {showLeft && group && (
                    <>
                        <div
                            className="absolute inset-0 bottom-14 z-20 bg-black/30 md:bottom-0 lg:hidden"
                            onClick={() => setLeftOpen(false)}
                        />
                        <SidePanel
                            group={group}
                            path={path}
                            width={panelWidth}
                            onResize={setPanelWidth}
                            onClose={() => setLeftOpen(false)}
                        />
                    </>
                )}

                <main className="min-h-0 min-w-0 flex-1 overflow-hidden bg-white dark:bg-zinc-900">{children}</main>

                {rightTab && (
                    <>
                        <div
                            className="absolute inset-0 bottom-14 z-20 bg-black/30 md:right-12 md:bottom-0 xl:hidden"
                            onClick={() => setRightTab(null)}
                        />
                        <RightPanel tab={rightTab} onClose={() => setRightTab(null)} />
                    </>
                )}
                <RightRail active={rightTab} onPick={(tab) => setRightTab(rightTab === tab ? null : tab)} />
            </div>

            <StatusBar />
        </div>
    );
}
