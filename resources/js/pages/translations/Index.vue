<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { Download, Upload } from 'lucide-vue-next';
import { computed, reactive, ref, watch } from 'vue';

import TranslationRow, { type TranslationRowData } from '@/components/translations/TranslationRow.vue';
import Button from '@/components/ui/Button.vue';
import Pagination from '@/components/ui/Pagination.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import Select from '@/components/ui/Select.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Paginated, SharedProps } from '@/types';

const props = defineProps<{
    rows: Paginated<TranslationRowData>;
    filters: { locale: string; group: string; search: string; status: string };
    groups: string[];
    sourceLocale: string;
}>();

const { t } = useI18n();
const languages = computed(() => usePage<SharedProps>().props.languages ?? []);

const groupLabels = computed<Record<string, string>>(() => ({
    ui: t('Interface'),
    messages: t('Server messages'),
    validation: t('Validation messages'),
    attributes: t('Field names'),
}));

const can = useCan();
const { push } = useToasts();
const filters = reactive({ ...props.filters });
const picker = ref<HTMLInputElement | null>(null);
const importing = ref(false);

function importFile(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;

    router.post(
        admin('/translation-imports'),
        { locale: props.filters.locale, file },
        {
            forceFormData: true,
            preserveScroll: true,
            onStart: () => (importing.value = true),
            onFinish: () => {
                importing.value = false;
                input.value = '';
            },
            onError: (errors) => push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
        },
    );
}

watch(filters, () => {
    router.get(
        admin('/translations'),
        {
            locale: filters.locale,
            group: filters.group,
            search: filters.search || undefined,
            status: filters.status || undefined,
        },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});
</script>

<template>
    <AppLayout :title="t('Translations')">
        <template #actions>
            <Button variant="secondary" :href="admin(`/translation-exports/${props.filters.locale}`)" download>
                <Download class="size-4" aria-hidden="true" />
                {{ t('Export JSON') }}
            </Button>
            <template v-if="can('translations.update')">
                <input
                    ref="picker"
                    type="file"
                    accept=".json,application/json"
                    class="sr-only"
                    tabindex="-1"
                    :aria-label="t('Translations file')"
                    @change="importFile"
                />
                <Button variant="secondary" :disabled="importing" @click="picker?.click()">
                    <Upload class="size-4" aria-hidden="true" />
                    {{ t('Import JSON') }}
                </Button>
            </template>
        </template>
        <p class="mb-6 max-w-2xl text-sm text-muted">
            {{
                t(
                    'Edit how the application reads in each language. Your text replaces the shipped translation until you reset it, and every change is recorded in the audit log.',
                )
            }}
        </p>

        <div class="mb-4 flex flex-wrap items-center gap-3">
            <div class="w-44">
                <Select v-model="filters.locale" :aria-label="t('Language')">
                    <option v-for="language in languages" :key="language.code" :value="language.code">
                        {{ language.name }}
                    </option>
                </Select>
            </div>
            <div class="w-48">
                <Select v-model="filters.group" :aria-label="t('Group')">
                    <option v-for="group in groups" :key="group" :value="group">
                        {{ groupLabels[group] ?? group }}
                    </option>
                </Select>
            </div>
            <SearchInput v-model="filters.search" :placeholder="t('Search text')" />
            <div class="w-44">
                <Select v-model="filters.status" :aria-label="t('Filter by status')">
                    <option value="">{{ t('Any status') }}</option>
                    <option value="missing">{{ t('Missing') }}</option>
                    <option value="edited">{{ t('Edited') }}</option>
                </Select>
            </div>
        </div>

        <p v-if="rows.data.length === 0" class="rounded-card border border-rule p-6 text-sm text-muted">
            {{ t('No texts match these filters.') }}
        </p>
        <ul v-else class="divide-y divide-rule border-y border-rule">
            <TranslationRow
                v-for="row in rows.data"
                :key="`${filters.locale}:${filters.group}:${row.source}`"
                :row="row"
                :locale="props.filters.locale"
                :group="props.filters.group"
                :source-locale="sourceLocale"
            />
        </ul>

        <Pagination class="mt-4" :links="rows.links" :from="rows.from" :to="rows.to" :total="rows.total" />
    </AppLayout>
</template>
