import Icon from '../Icon';
import { useRightTabs, type RightTab } from './RightPanel';

/** The narrow rail at the right edge: one icon for each tool of the right-hand panel. */
export default function RightRail({ active, onPick }: { active: RightTab | null; onPick: (tab: RightTab) => void }) {
    const rightTabs = useRightTabs();

    return (
        <nav
            aria-label="Herramientas"
            className="shell shell-line hidden w-12 shrink-0 flex-col items-center gap-1 border-l py-2 md:flex"
        >
            {rightTabs.map((tab) => {
                const selected = active === tab.id;

                return (
                    <button
                        key={tab.id}
                        type="button"
                        title={tab.label}
                        aria-label={tab.label}
                        aria-pressed={selected}
                        onClick={() => onPick(tab.id)}
                        className={`shell-button size-10 ${selected ? 'bg-zinc-200/70 text-zinc-900 dark:bg-zinc-800 dark:text-zinc-100' : ''}`}
                    >
                        <Icon name={tab.icon} className="size-5" />
                    </button>
                );
            })}
        </nav>
    );
}
