<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, usePage } from '@inertiajs/vue3';
import { ChevronDown, LogOut, UserRound } from 'lucide-vue-next';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import AppearanceToggle from '@/components/AppearanceToggle.vue';
import type { SharedProps } from '@/types';

const user = computed(() => usePage<SharedProps>().props.auth.user);
const open = ref(false);
const root = ref<HTMLElement | null>(null);

function close(event: Event) {
    if (root.value && !root.value.contains(event.target as Node)) open.value = false;
}

function onKey(event: KeyboardEvent) {
    if (event.key === 'Escape') open.value = false;
}

onMounted(() => {
    document.addEventListener('click', close);
    document.addEventListener('keydown', onKey);
});
onBeforeUnmount(() => {
    document.removeEventListener('click', close);
    document.removeEventListener('keydown', onKey);
});
</script>

<template>
    <div v-if="user" ref="root" class="relative">
        <button
            type="button"
            class="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
            :aria-expanded="open"
            aria-haspopup="menu"
            @click="open = !open"
        >
            <span
                class="grid size-7 place-items-center rounded-full bg-zinc-200 text-xs font-semibold text-zinc-700 dark:bg-zinc-700 dark:text-zinc-200"
            >
                {{ user.name.charAt(0).toUpperCase() }}
            </span>
            <span class="hidden font-medium sm:inline">{{ user.name }}</span>
            <ChevronDown class="size-4 text-zinc-400" aria-hidden="true" />
        </button>

        <div
            v-show="open"
            role="menu"
            class="absolute right-0 z-30 mt-2 w-64 rounded-lg border border-zinc-200 bg-white p-1 shadow-lg dark:border-zinc-800 dark:bg-zinc-900"
        >
            <div class="px-3 py-2">
                <p class="truncate text-sm font-medium">{{ user.name }}</p>
                <p class="truncate text-xs text-zinc-500 dark:text-zinc-400">{{ user.email }}</p>
            </div>
            <div class="px-3 pb-2">
                <AppearanceToggle />
            </div>
            <div class="my-1 h-px bg-zinc-100 dark:bg-zinc-800" />
            <Link
                :href="admin('/profile')"
                role="menuitem"
                class="flex items-center gap-2 rounded-md px-3 py-2 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
            >
                <UserRound class="size-4" aria-hidden="true" />
                Profile
            </Link>
            <Link
                :href="admin('/logout')"
                method="delete"
                as="button"
                role="menuitem"
                class="flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
            >
                <LogOut class="size-4" aria-hidden="true" />
                Log out
            </Link>
        </div>
    </div>
</template>
