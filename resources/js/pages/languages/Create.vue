<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import LanguageForm, { type LanguageFormData } from '@/components/languages/LanguageForm.vue';
import Button from '@/components/ui/Button.vue';
import { admin } from '@/composables/useAdmin';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

const { t } = useI18n();

const form = useForm<LanguageFormData>({ code: '', name: '', is_active: true, is_default: false, sort_order: 0 });
</script>

<template>
    <AppLayout :title="t('New language')">
        <form class="grid max-w-3xl gap-6" @submit.prevent="form.post(admin('/languages'))">
            <LanguageForm :form="form" />
            <div class="flex justify-end gap-2">
                <Button variant="secondary" :href="admin('/languages')">{{ t('Cancel') }}</Button>
                <Button type="submit" :disabled="form.processing">{{ t('Add language') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
