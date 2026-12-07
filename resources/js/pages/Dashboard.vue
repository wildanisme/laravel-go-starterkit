<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { ChevronRight } from 'lucide-vue-next';
import { computed } from 'vue';

import NavIcon from '@/components/NavIcon.vue';
import { admin } from '@/composables/useAdmin';
import AppLayout from '@/layouts/AppLayout.vue';
import type { NavItem, SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const page = usePage<SharedProps>();
const user = computed(() => page.props.auth.user);

const pages = computed(() => {
    const flat: { item: NavItem; group: string | null }[] = [];
    const walk = (items: NavItem[], group: string | null) => {
        for (const item of items) {
            if (item.path && item.key !== 'dashboard') flat.push({ item, group });
            walk(item.children, item.path ? group : item.title);
        }
    };
    walk(page.props.navigation, null);

    return flat;
});
</script>

<template>
    <AppLayout :title="t('Dashboard')">
        <h2 class="text-display">{{ t('Welcome back, :name', { name: user?.name ?? '' }) }}</h2>
        <p class="mt-2 text-muted">
            <template v-if="pages.length">{{ t('These are the pages your roles let you open.') }}</template>
            <template v-else>{{
                t('Your roles don’t open any other pages yet. Ask an administrator for access.')
            }}</template>
        </p>

        <ul v-if="pages.length" class="mt-8 grid max-w-2xl border-t border-rule">
            <li v-for="{ item, group } in pages" :key="item.key" class="border-b border-rule">
                <Link
                    :href="admin(item.path!)"
                    class="group flex h-14 items-center gap-3 px-1 transition-colors duration-(--dur-micro) hover:bg-paper-3 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus"
                >
                    <NavIcon :name="item.icon" class="text-muted" />
                    <span class="font-medium">{{ item.title }}</span>
                    <span v-if="group" class="text-sm text-muted">{{ t('in :group', { group }) }}</span>
                    <span class="measured ml-auto text-xs text-muted">{{ admin(item.path!) }}</span>
                    <ChevronRight class="size-4 text-muted group-hover:text-ink" aria-hidden="true" />
                </Link>
            </li>
        </ul>
    </AppLayout>
</template>
