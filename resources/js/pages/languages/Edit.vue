<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import LanguageForm, { type LanguageFormData } from '@/components/languages/LanguageForm.vue';
import Button from '@/components/ui/Button.vue';
import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Language } from '@/types';

const { t } = useI18n();

const props = defineProps<{ language: Language }>();

const form = useForm<LanguageFormData>({
    code: props.language.code,
    name: props.language.name,
    is_active: props.language.is_active,
    is_default: props.language.is_default,
    sort_order: props.language.sort_order,
});
</script>

<template>
    <AppLayout :title="t('Edit :name', { name: language.name })">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin(`/languages/${language.id}`))">
            <LanguageForm :form="form" editing :was-default="language.is_default" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/languages')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
