import { ref } from 'vue';

const rail = ref(false);
const openGroups = ref<string[]>([]);
let started = false;

function start() {
    if (started || typeof window === 'undefined') return;
    started = true;

    rail.value = document.documentElement.dataset.sidebar === 'rail';
    try {
        openGroups.value = JSON.parse(localStorage.getItem('nav-open') ?? '[]');
    } catch {
        openGroups.value = [];
    }
}

/**
 * The rail/full choice is applied to <html> by the inline script in app.html
 * before first paint, and the layout's width reads it from CSS, so a server
 * render never flashes the wrong width...
 */
export function useSidebar() {
    function toggleRail() {
        rail.value = !rail.value;
        document.documentElement.dataset.sidebar = rail.value ? 'rail' : 'full';
        localStorage.setItem('sidebar', rail.value ? 'rail' : 'full');
    }

    function setGroup(key: string, open: boolean) {
        const next = openGroups.value.filter((k) => k !== key);
        if (open) next.push(key);
        openGroups.value = next;
        localStorage.setItem('nav-open', JSON.stringify(next));
    }

    return { rail, openGroups, start, toggleRail, setGroup };
}
