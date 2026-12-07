<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { RotateCcw } from 'lucide-vue-next';
import { computed, watch } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import InputError from '@/components/ui/InputError.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';

export interface TranslationRowData {
    source: string;
    shipped: string;
    edited: string;
    edited_id: number;
    fallback: string;
    placeholders: string[];
}

const props = defineProps<{ row: TranslationRowData; locale: string; group: string; sourceLocale: string }>();

const { t } = useI18n();
const can = useCan();

const current = computed(() => props.row.edited || props.row.shipped);
const form = useForm({ locale: props.locale, group: props.group, source: props.row.source, value: current.value });

// A save or reset reloads the row; take its new text unless it's being edited.
watch(current, (value) => {
    if (!form.isDirty) form.defaults({ ...form.data(), value }).reset();
});

const status = computed(() => {
    if (props.row.edited) return { tone: 'info' as const, label: t('Edited') };
    if (props.row.shipped) return { tone: 'success' as const, label: t('Translated') };
    if (props.locale === props.sourceLocale) return { tone: 'neutral' as const, label: t('Original text') };

    return { tone: 'warning' as const, label: t('Missing') };
});

function save() {
    form.put(admin('/translations'), {
        preserveScroll: true,
        preserveState: true,
        onSuccess: () => form.defaults(),
    });
}

function reset() {
    router.delete(admin(`/translations/${props.row.edited_id}`), { preserveScroll: true, preserveState: true });
}
</script>

<template>
    <li class="grid gap-3 py-4 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] md:gap-6">
        <div class="min-w-0">
            <p class="text-sm break-words whitespace-pre-wrap" :lang="sourceLocale">{{ row.source }}</p>
            <div class="mt-2 flex flex-wrap items-center gap-1.5">
                <Badge :tone="status.tone">{{ status.label }}</Badge>
                <code v-for="name in row.placeholders" :key="name" class="measured text-xs text-muted"
                    >:{{ name }}</code
                >
            </div>
        </div>
        <form class="grid min-w-0 gap-2" @submit.prevent="save">
            <textarea
                v-model="form.value"
                :lang="locale"
                rows="2"
                :readonly="!can('translations.update')"
                :placeholder="row.fallback"
                :aria-label="t('Translation of “:text”', { text: row.source })"
                :aria-invalid="!!form.errors.value || undefined"
                class="block w-full resize-y rounded-card border border-rule-2 bg-paper-3 px-3 py-2 text-md text-ink outline-none placeholder:text-muted hover:border-muted focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-focus aria-invalid:border-bad sm:text-sm"
            />
            <InputError :message="form.errors.value || form.errors.source" />
            <div v-if="can('translations.update')" class="flex flex-wrap justify-end gap-2">
                <Button
                    v-if="row.edited_id"
                    type="button"
                    variant="ghost"
                    size="sm"
                    :title="row.shipped ? t('Back to: :text', { text: row.shipped }) : undefined"
                    @click="reset"
                >
                    <RotateCcw class="size-4" aria-hidden="true" />
                    {{ t('Reset') }}
                </Button>
                <Button
                    type="submit"
                    size="sm"
                    variant="secondary"
                    :disabled="form.processing || !form.isDirty || !form.value.trim()"
                >
                    {{ t('Save') }}
                </Button>
            </div>
        </form>
    </li>
</template>
