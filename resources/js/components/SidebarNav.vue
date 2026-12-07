<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import NavNode from '@/components/NavNode.vue';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const page = usePage<SharedProps>();
const items = computed(() => page.props.navigation);
const url = computed(() => page.url.split('?')[0]);
</script>

<template>
    <nav :aria-label="t('Main')">
        <ul class="grid gap-0.5">
            <NavNode v-for="item in items" :key="item.key" :item="item" :url="url" />
        </ul>
    </nav>
</template>
