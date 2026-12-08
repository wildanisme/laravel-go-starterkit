<script setup lang="ts">
import { useBrand } from '@/composables/useBrand';
import { Link, router, usePage } from '@inertiajs/vue3';
import { LogOut, Menu, PanelLeftClose, PanelLeftOpen, UserRoundSearch, X } from 'lucide-vue-next';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import AppLogo from '@/components/AppLogo.vue';
import SidebarNav from '@/components/SidebarNav.vue';
import ToastStack from '@/components/ToastStack.vue';
import LanguageSwitcher from '@/components/LanguageSwitcher.vue';
import UserMenu from '@/components/UserMenu.vue';
import { admin } from '@/composables/useAdmin';
import { useSidebar } from '@/composables/useSidebar';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

defineProps<{ title: string }>();

const { rail, start, toggleRail } = useSidebar();
const auth = computed(() => usePage<SharedProps>().props.auth);
const drawer = ref<HTMLDialogElement | null>(null);

function openDrawer() {
    drawer.value?.showModal();
}

function closeDrawer() {
    drawer.value?.close();
}

function onKey(event: KeyboardEvent) {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'b') {
        event.preventDefault();
        toggleRail();
    }
}

const stopListening = router.on('navigate', closeDrawer);

onMounted(() => {
    start();
    document.addEventListener('keydown', onKey);
});
onBeforeUnmount(() => {
    stopListening();
    document.removeEventListener('keydown', onKey);
});

const iconButton =
    'grid size-9 place-items-center rounded-pill text-muted transition-colors duration-(--dur-micro) hover:bg-paper-3 hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus';

const brandTheme = useBrand();
</script>

<template>
    <div class="min-h-screen bg-paper nav:pl-(--aside)" :class="brandTheme.class" :style="brandTheme.style">
        <aside
            data-aside
            class="fixed inset-y-0 left-0 z-(--z-sticky-nav) hidden w-(--aside) flex-col border-r border-rule bg-paper nav:flex"
        >
            <div class="flex h-14 shrink-0 items-center px-4 rail:justify-center rail:px-0">
                <Link
                    :href="admin('/dashboard')"
                    :aria-label="t('Dashboard')"
                    class="flex max-w-full min-w-0 rounded-pill focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
                >
                    <AppLogo />
                </Link>
            </div>
            <div class="flex-1 overflow-y-auto px-3 pt-2 pb-6 rail:px-2"><SidebarNav /></div>
        </aside>

        <dialog
            ref="drawer"
            :aria-label="t('Menu')"
            class="m-0 h-dvh max-h-none w-72 max-w-[85vw] border-r border-rule bg-paper-2 p-0 text-ink backdrop:bg-paper-3/75 nav:hidden"
            @click.self="closeDrawer"
        >
            <div class="flex h-14 items-center justify-between gap-3 px-4">
                <AppLogo />
                <button type="button" :class="iconButton" :aria-label="t('Close menu')" @click="closeDrawer">
                    <X class="size-5" aria-hidden="true" />
                </button>
            </div>
            <div class="px-3 pt-2 pb-6"><SidebarNav /></div>
        </dialog>

        <div
            v-if="auth.impersonator"
            role="status"
            class="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-accent/40 bg-accent-soft px-4 py-2 text-sm text-ink nav:px-6"
        >
            <UserRoundSearch class="size-4 shrink-0 text-accent" aria-hidden="true" />
            <p class="min-w-0 flex-1">
                {{ t('You’re signed in as') }} <strong class="font-medium">{{ auth.user?.name }}</strong>.
                {{ t('Your own account is :name.', { name: auth.impersonator.name }) }}
            </p>
            <Link
                :href="admin('/impersonation')"
                method="delete"
                as="button"
                class="inline-flex h-8 shrink-0 items-center gap-2 rounded-pill bg-accent px-3 font-medium whitespace-nowrap text-accent-ink transition-colors duration-(--dur-micro) hover:bg-accent/88 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                <LogOut class="size-4" aria-hidden="true" />
                {{ t('Stop impersonating') }}
            </Link>
        </div>

        <header
            class="sticky top-0 z-(--z-sticky) flex h-14 items-center gap-2 border-b border-rule bg-paper px-4 nav:px-6"
        >
            <button type="button" :class="[iconButton, 'nav:hidden']" :aria-label="t('Open menu')" @click="openDrawer">
                <Menu class="size-5" aria-hidden="true" />
            </button>
            <button
                type="button"
                :class="[iconButton, 'hidden nav:grid']"
                :aria-label="rail ? t('Expand sidebar') : t('Collapse sidebar')"
                :title="rail ? t('Expand sidebar (Ctrl+B)') : t('Collapse sidebar (Ctrl+B)')"
                @click="toggleRail"
            >
                <PanelLeftOpen v-if="rail" class="size-5" aria-hidden="true" />
                <PanelLeftClose v-else class="size-5" aria-hidden="true" />
            </button>
            <h1 class="min-w-0 truncate text-title">{{ title }}</h1>
            <div class="ml-auto flex items-center gap-2">
                <slot name="toolbar" />
                <LanguageSwitcher />
                <UserMenu />
            </div>
        </header>

        <main class="mx-auto max-w-[76rem] px-4 py-6 nav:px-8 nav:py-8">
            <div v-if="$slots.actions" class="mb-6 flex flex-wrap items-center justify-end gap-2">
                <slot name="actions" />
            </div>
            <slot />
        </main>

        <ToastStack />
    </div>
</template>
