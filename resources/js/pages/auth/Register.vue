<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, useForm } from '@inertiajs/vue3';
import { UserPlus } from 'lucide-vue-next';

import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });

function submit() {
    form.post(admin('/register'), { onFinish: () => form.reset('password', 'password_confirmation') });
}
</script>

<template>
    <GuestLayout :title="t('Create an account')" :description="t('Enter your details below to get started.')">
        <form class="grid gap-4" @submit.prevent="submit">
            <Field :label="t('Name')" for="name" :error="form.errors.name">
                <Input
                    id="name"
                    v-model="form.name"
                    autocomplete="name"
                    required
                    autofocus
                    :invalid="!!form.errors.name"
                />
            </Field>

            <Field :label="t('Email address')" for="email" :error="form.errors.email">
                <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="username"
                    required
                    :invalid="!!form.errors.email"
                />
            </Field>

            <Field :label="t('Password')" for="password" :error="form.errors.password">
                <Input
                    id="password"
                    v-model="form.password"
                    type="password"
                    autocomplete="new-password"
                    required
                    :invalid="!!form.errors.password"
                />
            </Field>

            <Field
                :label="t('Confirm password')"
                for="password_confirmation"
                :error="form.errors.password_confirmation"
            >
                <Input
                    id="password_confirmation"
                    v-model="form.password_confirmation"
                    type="password"
                    autocomplete="new-password"
                    required
                />
            </Field>

            <Button type="submit" class="w-full" :disabled="form.processing">
                <UserPlus class="size-4" aria-hidden="true" />
                {{ t('Create account') }}
            </Button>
        </form>

        <template #footer>
            {{ t('Already have an account?') }}
            <Link
                :href="admin('/login')"
                class="rounded-chip font-medium text-ink underline underline-offset-4 hover:text-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                {{ t('Log in') }}
            </Link>
        </template>
    </GuestLayout>
</template>
