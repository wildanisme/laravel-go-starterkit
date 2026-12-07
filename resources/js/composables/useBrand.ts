import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import type { BrandPalette, SharedProps } from '@/types';

// The server works the brand colour into accents that stay readable in
// each theme (brand/brand.go); the brand class in app.css swaps them in
// for the theme's own, light or dark.
function variables(theme: BrandPalette) {
    return {
        '--brand-light-accent': theme.light.accent,
        '--brand-light-ink': theme.light.ink,
        '--brand-light-soft': theme.light.soft,
        '--brand-dark-accent': theme.dark.accent,
        '--brand-dark-ink': theme.dark.ink,
        '--brand-dark-soft': theme.dark.soft,
    };
}

// applyBrand puts the palette on the whole document, so dialogs and toasts
// outside a layout take it too.
export function applyBrand(theme: BrandPalette | null | undefined) {
    const root = document.documentElement;
    root.classList.toggle('brand', Boolean(theme));
    for (const [name, value] of Object.entries(theme ? variables(theme) : variables(blank))) {
        if (theme) root.style.setProperty(name, value);
        else root.style.removeProperty(name);
    }
}

const blank: BrandPalette = { light: { accent: '', ink: '', soft: '' }, dark: { accent: '', ink: '', soft: '' } };

// useBrand binds the palette to a layout's root, so a page rendered on the
// server shows the brand before any script runs.
export function useBrand() {
    const page = usePage<SharedProps>();

    return computed(() => {
        const theme = page.props.site?.theme;

        return theme ? { class: 'brand', style: variables(theme) } : { class: '', style: {} };
    });
}
