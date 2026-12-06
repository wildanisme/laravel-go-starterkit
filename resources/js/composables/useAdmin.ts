import { usePage } from '@inertiajs/vue3';

import type { SharedProps } from '@/types';

/** Prefixes a path with the admin panel's base path, which the server shares. */
export function admin(path = ''): string {
    const base = (usePage().props as unknown as SharedProps).adminPath ?? '/administrator';

    return base + path;
}
