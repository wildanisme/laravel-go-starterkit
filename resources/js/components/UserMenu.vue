<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, usePage } from '@inertiajs/vue3';
import { ChevronDown, LogOut, UserRound } from 'lucide-vue-next';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import AppearanceToggle from '@/components/AppearanceToggle.vue';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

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
            class="flex h-9 items-center gap-2 rounded-pill pr-2 pl-1 text-sm whitespace-nowrap text-ink transition-colors duration-(--dur-micro) hover:bg-paper-3 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            :aria-expanded="open"
            aria-haspopup="menu"
            @click="open = !open"
        >
            <span class="grid size-7 place-items-center rounded-pill bg-accent-soft text-xs font-medium text-ink">
                {{ user.name.charAt(0).toUpperCase() }}
            </span>
            <span class="hidden max-w-40 truncate font-medium sm:inline">{{ user.name }}</span>
            <ChevronDown class="size-4 text-muted" aria-hidden="true" />
        </button>

        <div
            v-show="open"
            role="menu"
            class="absolute right-0 z-(--z-dropdown) mt-2 w-64 rounded-card border border-rule-2 bg-paper-2 p-1"
        >
            <div class="px-3 py-2">
                <p class="truncate text-sm font-medium text-ink">{{ user.name }}</p>
                <p class="measured truncate text-xs text-muted">{{ user.email }}</p>
            </div>
            <div class="px-3 pb-2">
                <AppearanceToggle />
            </div>
            <div class="my-1 h-px bg-rule" />
            <Link
                :href="admin('/profile')"
                role="menuitem"
                class="flex h-9 items-center gap-2 rounded-pill px-3 text-sm text-ink-2 transition-colors duration-(--dur-micro) hover:bg-paper-3 hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus"
            >
                <UserRound class="size-4" aria-hidden="true" />
                {{ t('Profile') }}
            </Link>
            <Link
                :href="admin('/logout')"
                method="delete"
                as="button"
                role="menuitem"
                class="flex h-9 w-full items-center gap-2 rounded-pill px-3 text-sm text-ink-2 transition-colors duration-(--dur-micro) hover:bg-paper-3 hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus"
            >
                <LogOut class="size-4" aria-hidden="true" />
                {{ t('Log out') }}
            </Link>
        </div>
    </div>
</template>
