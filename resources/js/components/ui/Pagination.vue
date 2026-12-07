<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from 'lucide-vue-next';

import type { PaginationLink } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

defineProps<{ links: PaginationLink[]; from: number | null; to: number | null; total: number }>();

function kind(link: PaginationLink): 'previous' | 'next' | 'page' {
    if (link.label.includes('Previous')) return 'previous';
    if (link.label.includes('Next')) return 'next';

    return 'page';
}
</script>

<template>
    <div class="flex flex-wrap items-center justify-between gap-3 text-sm">
        <p class="text-muted">
            <template v-if="total">
                <span class="tabular-nums">{{
                    t(':from to :to of :total', { from: from ?? 0, to: to ?? 0, total })
                }}</span>
            </template>
            <template v-else>{{ t('No results') }}</template>
        </p>
        <nav v-if="links.length > 3" class="flex items-center gap-1" :aria-label="t('Pagination')">
            <template v-for="(link, index) in links" :key="index">
                <component
                    :is="link.url ? Link : 'span'"
                    :href="link.url ?? undefined"
                    preserve-scroll
                    :aria-current="link.active ? 'page' : undefined"
                    :aria-label="
                        kind(link) === 'previous'
                            ? t('Previous page')
                            : kind(link) === 'next'
                              ? t('Next page')
                              : undefined
                    "
                    :aria-disabled="link.url ? undefined : 'true'"
                    class="inline-flex h-8 min-w-8 items-center justify-center rounded-pill px-2 tabular-nums transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
                    :class="[
                        link.active ? 'border border-rule-2 bg-paper-2 font-medium text-ink' : 'text-muted',
                        link.url && !link.active ? 'hover:bg-paper-3 hover:text-ink' : '',
                        !link.url ? 'opacity-40' : '',
                    ]"
                >
                    <ChevronLeft v-if="kind(link) === 'previous'" class="size-4" aria-hidden="true" />
                    <ChevronRight v-else-if="kind(link) === 'next'" class="size-4" aria-hidden="true" />
                    <template v-else>{{ link.label }}</template>
                </component>
            </template>
        </nav>
    </div>
</template>
