<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import NavIcon from '@/components/NavIcon.vue';
import { admin } from '@/composables/useAdmin';
import type { NavItem, SharedProps } from '@/types';

const page = usePage<SharedProps>();
const items = computed(() => page.props.navigation);

function isActive(path: string | null): boolean {
    if (!path) return false;
    const url = page.url.split('?')[0];
    const target = admin(path);

    return url === target || url.startsWith(target + '/');
}

function linkClass(item: NavItem): string[] {
    return [
        'flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition',
        isActive(item.path)
            ? 'bg-zinc-100 text-zinc-900 dark:bg-zinc-800 dark:text-white'
            : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800/60 dark:hover:text-white',
    ];
}
</script>

<template>
    <nav class="grid gap-6" aria-label="Main">
        <template v-for="item in items" :key="item.key">
            <div v-if="item.children.length" class="grid gap-1">
                <p class="px-3 text-xs font-medium tracking-wide text-zinc-400 uppercase dark:text-zinc-500">
                    {{ item.title }}
                </p>
                <template v-for="child in item.children" :key="child.key">
                    <Link v-if="child.path" :href="admin(child.path)" :class="linkClass(child)">
                        <NavIcon :name="child.icon" />
                        {{ child.title }}
                    </Link>
                </template>
            </div>
            <Link v-else-if="item.path" :href="admin(item.path)" :class="linkClass(item)">
                <NavIcon :name="item.icon" />
                {{ item.title }}
            </Link>
        </template>
    </nav>
</template>
