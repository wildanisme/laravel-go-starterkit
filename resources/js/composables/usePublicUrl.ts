import { usePage } from '@inertiajs/vue3';

import type { PublicLocale } from '@/types';

// usePublicUrl puts a public path, such as /about, under the current page's
// language: /about in the default language, /en/about in English.
export function usePublicUrl() {
    const page = usePage<{ publicLocale?: PublicLocale }>();

    return (path: string) => {
        const prefix = page.props.publicLocale?.prefix ?? '';
        if (!prefix) return path;

        return path === '/' ? prefix : prefix + path;
    };
}
