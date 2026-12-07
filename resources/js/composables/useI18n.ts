import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import type { SharedProps } from '@/types';

type Replacements = Record<string, string | number>;

// Text is written in English and looked up as-is; English needs no
// dictionary, so a missing entry simply shows the English text.
export function useI18n() {
    const page = usePage<SharedProps>();
    const locale = computed(() => page.props.locale ?? 'en');

    function t(text: string, replacements: Replacements = {}): string {
        const translated = page.props.translations?.[text] || text;

        return translated.replace(/:([A-Za-z]+)/g, (token, name: string) =>
            name in replacements ? String(replacements[name]) : token,
        );
    }

    return { t, locale };
}
