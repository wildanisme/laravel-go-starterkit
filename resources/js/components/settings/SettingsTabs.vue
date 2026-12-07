<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';

import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';

defineProps<{ current: string }>();

const { t } = useI18n();

const sections = computed(() => [
    { key: 'general', label: t('General') },
    { key: 'identity', label: t('Identity') },
    { key: 'social', label: t('Social media') },
    { key: 'storage', label: t('Storage') },
]);
</script>

<template>
    <nav :aria-label="t('Site settings')" class="mb-6 flex gap-6 overflow-x-auto border-b border-rule text-sm">
        <Link
            v-for="section in sections"
            :key="section.key"
            :href="admin(`/site-settings/${section.key}`)"
            :aria-current="section.key === current ? 'page' : undefined"
            class="-mb-px shrink-0 rounded-t-chip border-b-2 pb-2.5 transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
            :class="
                section.key === current
                    ? 'border-accent font-medium text-ink'
                    : 'border-transparent text-muted hover:text-ink'
            "
        >
            {{ section.label }}
        </Link>
    </nav>
</template>
