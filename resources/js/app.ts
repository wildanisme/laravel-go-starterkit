import '@fontsource-variable/atkinson-hyperlegible-mono';
import '@fontsource-variable/host-grotesk';
import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/vue3';

import { applyBrand } from '@/composables/useBrand';
import { pushFlash } from '@/composables/useToasts';
import type { Site } from '@/types';

router.on('flash', (event) => pushFlash(event.detail.flash as Record<string, unknown>));
router.on('navigate', (event) => {
    const locale = event.detail.page.props.locale;
    document.documentElement.lang = typeof locale === 'string' ? locale : 'en';
    applyBrand((event.detail.page.props.site as Site | undefined)?.theme);
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
