import { useDark } from '../hooks/useDark';
import Icon from './Icon';

/** Switches between dark and light; the choice is remembered in localStorage. */
export default function ThemeToggle({ className = 'shell-button' }: { className?: string }) {
    const dark = useDark();

    function toggle() {
        const next = !dark;
        document.documentElement.classList.toggle('dark', next);
        localStorage.setItem('theme', next ? 'dark' : 'light');
    }

    const label = dark ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro';

    return (
        <button type="button" onClick={toggle} aria-label={label} title={label} className={className}>
            <Icon name={dark ? 'sun' : 'moon'} className="size-[18px]" />
        </button>
    );
}
