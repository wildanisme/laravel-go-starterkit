<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { Languages } from 'lucide-vue-next';
import { computed } from 'vue';

import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';
import type { SharedProps } from '@/types';

const { t, locale } = useI18n();
const languages = computed(() => usePage<SharedProps>().props.languages ?? []);

// Each language is named in itself ("Bahasa Indonesia", "English"), so
// someone who can't read the current one still finds their own.
function choose(event: Event) {
    const code = (event.target as HTMLSelectElement).value;
    if (code === locale.value) return;

    router.put(admin('/locale'), { locale: code }, { preserveScroll: true });
}
</script>

<template>
    <label v-if="languages.length > 1" class="relative inline-flex items-center">
        <span class="sr-only">{{ t('Language') }}</span>
        <Languages class="pointer-events-none absolute left-2.5 size-4 text-muted" aria-hidden="true" />
        <select
            :value="locale"
            class="h-8 rounded-pill border border-rule bg-paper py-0 pr-7 pl-8 text-sm text-ink outline-none hover:border-rule-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            @change="choose"
        >
            <option v-for="language in languages" :key="language.code" :value="language.code" :lang="language.code">
                {{ language.name }}
            </option>
        </select>
    </label>
</template>
