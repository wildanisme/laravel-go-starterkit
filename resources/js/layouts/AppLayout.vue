<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, router } from '@inertiajs/vue3';
import { Menu, X } from 'lucide-vue-next';
import { onBeforeUnmount, ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import SidebarNav from '@/components/SidebarNav.vue';
import ToastStack from '@/components/ToastStack.vue';
import UserMenu from '@/components/UserMenu.vue';

defineProps<{ title: string }>();

const drawerOpen = ref(false);
const stopListening = router.on('navigate', () => (drawerOpen.value = false));

onBeforeUnmount(stopListening);
</script>

<template>
    <div class="min-h-screen lg:pl-64">
        <aside
            class="fixed inset-y-0 left-0 z-40 hidden w-64 flex-col border-r border-zinc-200 bg-white lg:flex dark:border-zinc-800 dark:bg-zinc-900"
        >
            <div class="flex h-16 items-center px-6">
                <Link :href="admin('/dashboard')"><AppLogo /></Link>
            </div>
            <div class="flex-1 overflow-y-auto px-3 py-4"><SidebarNav /></div>
        </aside>

        <div v-if="drawerOpen" class="fixed inset-0 z-40 lg:hidden">
            <div class="absolute inset-0 bg-zinc-900/50" @click="drawerOpen = false" />
            <aside class="relative flex h-full w-72 max-w-[85vw] flex-col bg-white dark:bg-zinc-900">
                <div class="flex h-16 items-center justify-between px-4">
                    <AppLogo />
                    <button
                        type="button"
                        class="rounded-md p-2 hover:bg-zinc-100 dark:hover:bg-zinc-800"
                        aria-label="Close menu"
                        @click="drawerOpen = false"
                    >
                        <X class="size-5" aria-hidden="true" />
                    </button>
                </div>
                <div class="flex-1 overflow-y-auto px-3 py-4"><SidebarNav /></div>
            </aside>
        </div>

        <header
            class="sticky top-0 z-30 flex h-16 items-center gap-3 border-b border-zinc-200 bg-white/90 px-4 backdrop-blur sm:px-6 dark:border-zinc-800 dark:bg-zinc-900/90"
        >
            <button
                type="button"
                class="rounded-md p-2 hover:bg-zinc-100 lg:hidden dark:hover:bg-zinc-800"
                aria-label="Open menu"
                @click="drawerOpen = true"
            >
                <Menu class="size-5" aria-hidden="true" />
            </button>
            <h1 class="truncate text-base font-semibold">{{ title }}</h1>
            <div class="ml-auto flex items-center gap-2">
                <slot name="toolbar" />
                <UserMenu />
            </div>
        </header>

        <main class="mx-auto max-w-6xl px-4 py-6 sm:px-6 sm:py-8">
            <div v-if="$slots.actions" class="mb-6 flex flex-wrap items-center justify-end gap-2">
                <slot name="actions" />
            </div>
            <slot />
        </main>

        <ToastStack />
    </div>
</template>
