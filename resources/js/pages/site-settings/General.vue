<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

export interface GeneralSettings {
    name: string;
}

const props = defineProps<{ general: GeneralSettings }>();

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.general');

const form = useForm({ name: props.general.name });
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="general" />

        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin('/site-settings/general'))">
            <fieldset :disabled="!editable" class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
                <Field :label="t('Site name')" for="name" :error="form.errors.name">
                    <Input id="name" v-model="form.name" required maxlength="100" :invalid="!!form.errors.name" />
                </Field>
            </fieldset>
            <div v-if="editable" class="flex justify-end">
                <Button type="submit" :disabled="form.processing || !form.isDirty">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
