<script setup lang="ts">
import { useBrand } from '@/composables/useBrand';
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import LanguageSwitcher from '@/components/LanguageSwitcher.vue';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

defineProps<{ title: string; description?: string }>();

const page = usePage<SharedProps>();
const status = computed(() => {
    const flashed = page.flash?.status;

    return typeof flashed === 'string' ? flashed : page.props.status;
});

const brandTheme = useBrand();
</script>

<template>
    <div class="flex min-h-screen flex-col bg-paper" :class="brandTheme.class" :style="brandTheme.style">
        <header class="flex h-14 items-center justify-between gap-4 border-b border-rule px-4 sm:px-6">
            <Link
                href="/"
                :aria-label="t('Home')"
                class="flex max-w-[60%] min-w-0 rounded-pill focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                <AppLogo />
            </Link>
            <div class="flex items-center gap-3">
                <span class="measured hidden text-xs text-muted sm:inline">{{ page.props.adminPath }}</span>
                <LanguageSwitcher />
            </div>
        </header>

        <main class="mx-auto flex w-full max-w-[22rem] flex-1 flex-col justify-center px-4 py-12">
            <h1 class="text-display">{{ title }}</h1>
            <p v-if="description" class="mt-2 text-muted">{{ description }}</p>

            <p
                v-if="status"
                role="status"
                class="mt-6 rounded-pill border border-ok/30 bg-ok-soft px-3 py-2 text-sm text-ok"
            >
                {{ status }}
            </p>

            <div class="mt-8">
                <slot />
            </div>

            <p v-if="$slots.footer" class="mt-8 border-t border-rule pt-6 text-sm text-muted">
                <slot name="footer" />
            </p>
        </main>
    </div>
</template>
