<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from 'lucide-vue-next';

import type { PaginationLink } from '@/types';

defineProps<{ links: PaginationLink[]; from: number | null; to: number | null; total: number }>();

function kind(link: PaginationLink): 'previous' | 'next' | 'page' {
    if (link.label.includes('Previous')) return 'previous';
    if (link.label.includes('Next')) return 'next';

    return 'page';
}
</script>

<template>
    <div class="flex flex-wrap items-center justify-between gap-3 text-sm">
        <p class="text-zinc-500 dark:text-zinc-400">
            <template v-if="total">Showing {{ from }}–{{ to }} of {{ total }}</template>
            <template v-else>No results</template>
        </p>
        <nav v-if="links.length > 3" class="flex items-center gap-1" aria-label="Pagination">
            <template v-for="(link, index) in links" :key="index">
                <component
                    :is="link.url ? Link : 'span'"
                    :href="link.url ?? undefined"
                    preserve-scroll
                    :aria-current="link.active ? 'page' : undefined"
                    :aria-label="kind(link) === 'page' ? undefined : kind(link)"
                    class="inline-flex h-8 min-w-8 items-center justify-center rounded-md px-2"
                    :class="[
                        link.active
                            ? 'bg-zinc-900 text-white dark:bg-white dark:text-zinc-900'
                            : 'text-zinc-600 dark:text-zinc-400',
                        link.url && !link.active ? 'hover:bg-zinc-100 dark:hover:bg-zinc-800' : '',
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
