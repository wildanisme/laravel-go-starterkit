import { ref } from 'vue';

export type Appearance = 'light' | 'dark' | 'system';

const appearance = ref<Appearance>('system');
let started = false;

function prefersDark(): boolean {
    return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

function apply(value: Appearance) {
    document.documentElement.classList.toggle('dark', value === 'dark' || (value === 'system' && prefersDark()));
}

function start() {
    if (started || typeof window === 'undefined') return;
    started = true;

    const stored = localStorage.getItem('appearance');
    if (stored === 'light' || stored === 'dark' || stored === 'system') appearance.value = stored;

    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (appearance.value === 'system') apply('system');
    });
}

/**
 * The theme lives in localStorage so the inline script in app.html can apply
 * it before the first paint, avoiding a flash of the wrong theme.
 */
export function useAppearance() {
    start();

    function set(value: Appearance) {
        appearance.value = value;
        localStorage.setItem('appearance', value);
        apply(value);
    }

    return { appearance, set };
}
