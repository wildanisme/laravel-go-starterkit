<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { useI18n } from '@/composables/useI18n';
import type { SharedProps } from '@/types';

// One input per offered language for a field whose content an admin
// translates by hand; a blank one shows the main field instead.
const props = defineProps<{
    id: string;
    label: string;
    errors: Record<string, string | undefined>;
    field: string;
    maxlength?: number;
}>();

const model = defineModel<Record<string, string>>({ required: true });

const { t } = useI18n();
const languages = computed(() => usePage<SharedProps>().props.languages ?? []);

function update(code: string, value: string | number | null | undefined) {
    model.value = { ...model.value, [code]: String(value ?? '') };
}
</script>

<template>
    <fieldset v-if="languages.length > 1" class="sm:col-span-2">
        <legend class="mb-3 text-sm text-muted">
            {{ t('Translations of :field. Leave one blank to show the main text in that language.', { field: label }) }}
        </legend>
        <div class="grid gap-4 sm:grid-cols-2">
            <Field
                v-for="language in languages"
                :key="language.code"
                :label="t(':field in :language', { field: label, language: language.name })"
                :for="`${props.id}_${language.code}`"
                :error="errors[`${props.field}.${language.code}`]"
            >
                <Input
                    :id="`${props.id}_${language.code}`"
                    :model-value="model[language.code] ?? ''"
                    :lang="language.code"
                    :maxlength="maxlength"
                    :invalid="!!errors[`${props.field}.${language.code}`]"
                    @update:model-value="update(language.code, $event)"
                />
            </Field>
        </div>
    </fieldset>
</template>
