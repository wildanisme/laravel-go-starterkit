import type { Menu } from '@/types';

export function menuTitle(menu: Menu | undefined | null): string {
    if (!menu) return '—';

    return menu.parent ? `${menu.parent.title} › ${menu.title}` : menu.title;
}
