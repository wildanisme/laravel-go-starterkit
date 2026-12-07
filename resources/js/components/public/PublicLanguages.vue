<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import { useI18n } from '@/composables/useI18n';
import type { PublicLocale } from '@/types';

const { t } = useI18n();
const alternates = computed(() => usePage<{ publicLocale?: PublicLocale }>().props.publicLocale?.alternates ?? []);
</script>

<template>
    <ul v-if="alternates.length > 1" :aria-label="t('Language')" class="flex items-center gap-1 text-sm">
        <li v-for="language in alternates" :key="language.code">
            <Link
                :href="language.url"
                :hreflang="language.code"
                :lang="language.code"
                :aria-current="language.current ? 'page' : undefined"
                :title="language.name"
                class="rounded-chip px-2 py-1 uppercase transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
                :class="language.current ? 'font-medium text-ink' : 'text-muted hover:text-ink'"
            >
                {{ language.code }}
            </Link>
        </li>
    </ul>
</template>
