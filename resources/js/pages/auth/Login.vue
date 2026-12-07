<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, useForm, usePage } from '@inertiajs/vue3';
import { LogIn } from 'lucide-vue-next';

import Button from '@/components/ui/Button.vue';
import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';
import type { SharedProps } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const form = useForm({ email: '', password: '', remember: false });
const registration = usePage<SharedProps>().props.features.registration;

function submit() {
    form.post(admin('/login'), { onFinish: () => form.reset('password') });
}
</script>

<template>
    <GuestLayout :title="t('Log in to your account')" :description="t('Enter your email and password below.')">
        <form class="grid gap-4" @submit.prevent="submit">
            <Field :label="t('Email address')" for="email" :error="form.errors.email">
                <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    autocomplete="username"
                    required
                    autofocus
                    :invalid="!!form.errors.email"
                />
            </Field>

            <Field :label="t('Password')" for="password" :error="form.errors.password">
                <template #hint>
                    <Link
                        :href="admin('/forgot-password')"
                        class="rounded-chip text-sm text-muted underline-offset-4 hover:text-ink hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
                    >
                        {{ t('Forgot password?') }}
                    </Link>
                </template>
                <Input
                    id="password"
                    v-model="form.password"
                    type="password"
                    autocomplete="current-password"
                    required
                    :invalid="!!form.errors.password"
                />
            </Field>

            <label class="flex items-center gap-2 text-sm text-ink-2">
                <Checkbox v-model="form.remember" name="remember" />
                {{ t('Remember me') }}
            </label>

            <Button type="submit" class="w-full" :disabled="form.processing">
                <LogIn class="size-4" aria-hidden="true" />
                {{ t('Log in') }}
            </Button>
        </form>

        <template v-if="registration" #footer>
            {{ t('Don’t have an account?') }}
            <Link
                :href="admin('/register')"
                class="rounded-chip font-medium text-ink underline underline-offset-4 hover:text-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus"
            >
                {{ t('Sign up') }}
            </Link>
        </template>
    </GuestLayout>
</template>
