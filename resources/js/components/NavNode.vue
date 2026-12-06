<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronRight } from 'lucide-vue-next';
import { computed } from 'vue';

import NavIcon from '@/components/NavIcon.vue';
import { admin } from '@/composables/useAdmin';
import { useSidebar } from '@/composables/useSidebar';
import type { NavItem } from '@/types';

const props = defineProps<{ item: NavItem; url: string; depth?: number }>();

const { rail, openGroups, setGroup } = useSidebar();

function contains(item: NavItem, url: string): boolean {
    if (item.path) {
        const target = admin(item.path);
        if (url === target || url.startsWith(target + '/')) return true;
    }

    return item.children.some((child) => contains(child, url));
}

const isGroup = computed(() => props.item.children.length > 0);
const active = computed(() => contains(props.item, props.url));
const open = computed(() => openGroups.value.includes(props.item.key) || active.value);
const panelId = computed(() => `nav-${props.item.key}`);
const level = computed(() => props.depth ?? 0);
</script>

<template>
    <li v-if="isGroup">
        <button
            type="button"
            class="group flex h-9 w-full items-center gap-3 rounded-pill px-3 text-left text-sm text-ink-2 transition-colors duration-(--dur-micro) hover:bg-paper-3 hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus rail:hidden"
            :aria-expanded="open"
            :aria-controls="panelId"
            @click="setGroup(item.key, !open)"
        >
            <NavIcon :name="item.icon" class="text-muted" />
            <span class="min-w-0 flex-1 truncate">{{ item.title }}</span>
            <ChevronRight
                class="size-4 shrink-0 text-muted transition-transform duration-(--dur-micro)"
                :class="open ? 'rotate-90' : ''"
                aria-hidden="true"
            />
        </button>
        <div class="mx-3 my-2 hidden h-px bg-rule rail:block" aria-hidden="true" />
        <ul
            :id="panelId"
            class="relative mt-0.5 grid gap-0.5 pl-[1.375rem] before:absolute before:top-1 before:bottom-1 before:left-[1.125rem] before:w-px before:bg-rule rail:mt-0 rail:block rail:pl-0 rail:before:hidden"
            :class="open ? '' : 'hidden'"
        >
            <NavNode v-for="child in item.children" :key="child.key" :item="child" :url="url" :depth="level + 1" />
        </ul>
    </li>
    <li v-else-if="item.path">
        <Link
            :href="admin(item.path)"
            :aria-current="active ? 'page' : undefined"
            :title="rail ? item.title : undefined"
            class="relative flex h-9 items-center gap-3 rounded-pill px-3 text-sm transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus rail:justify-center rail:px-0"
            :class="
                active
                    ? 'bg-paper-3 font-medium text-ink before:absolute before:top-2 before:bottom-2 before:left-0 before:w-0.5 before:rounded-full before:bg-accent'
                    : 'text-ink-2 hover:bg-paper-3 hover:text-ink'
            "
        >
            <NavIcon :name="item.icon" :class="active ? 'text-accent' : 'text-muted'" />
            <span class="min-w-0 flex-1 truncate rail:sr-only">{{ item.title }}</span>
        </Link>
    </li>
</template>
