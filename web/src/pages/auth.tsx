import { PasswordRules, usePasswordPolicy, passwordRules } from '../components/password-rules'
import { useMe } from '../lib/auth'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import type { z } from 'zod'
import { useTranslation } from 'react-i18next'
import { useNavigate, useSearchParams, Link } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { ShieldCheck } from 'lucide-react'
import { api } from '../lib/api'
import { loginSchema, passwordSchema } from '../lib/schemas'
import type { Me, User } from '../lib/types'
import { Button } from '../components/ui/button'
import { ErrorNotice, Field, Input, useAction } from '../components/shared'
export function safeRedirectTarget(raw: string | null): string {
  if (
    !raw ||
    !raw.startsWith('/') ||
    raw.startsWith('//') ||
    raw.startsWith('/login') ||
    raw.startsWith('/change-password')
  ) {
    return '/'
  }
  return raw
}

export function LoginPage() {
  const { t } = useTranslation(),
    navigate = useNavigate(),
    [searchParams] = useSearchParams(),
    cache = useQueryClient(),
    state = useAction(),
    redirectTarget = safeRedirectTarget(searchParams.get('redirect'))
  const form = useForm<z.infer<typeof loginSchema>>({
    resolver: zodResolver(loginSchema),
    defaultValues: { username: '', password: '' },
  })
  return (
    <AuthFrame title={t('auth.title')} subtitle={t('auth.subtitle')}>
      <form
        onSubmit={form.handleSubmit((value) =>
          state.run(async () => {
            const result = await api<{ user: User }>('/auth/login', 'POST', value)
            cache.clear()
            const next = result.user.mustChangePassword
              ? redirectTarget !== '/'
                ? '/change-password?redirect=' + encodeURIComponent(redirectTarget)
                : '/change-password'
              : redirectTarget
            navigate(next, {
              replace: true,
            })
          }),
        )}
        noValidate
      >
        <ErrorNotice error={state.error} context="login" />
        <Field label={t('auth.username')} error={form.formState.errors.username?.message}>
          <Input autoComplete="username" autoFocus {...form.register('username')} />
        </Field>
        <Field label={t('auth.password')} error={form.formState.errors.password?.message}>
          <Input
            type="password"
            autoComplete="current-password"
            {...form.register('password')}
          />
        </Field>
        <Button type="submit" className="full-width" disabled={state.pending}>
          {t(state.pending ? 'common.loading' : 'auth.signIn')}
        </Button>
      </form>
      <p className="hint auth-note">{t('auth.securityNote')}</p>
    </AuthFrame>
  )
}
export function ChangePasswordPage() {
  const { t } = useTranslation(),
    navigate = useNavigate(),
    [searchParams] = useSearchParams(),
    cache = useQueryClient(),
    state = useAction(),
    redirectTarget = safeRedirectTarget(searchParams.get('redirect'))
  const form = useForm<z.infer<typeof passwordSchema>>({
    resolver: zodResolver(passwordSchema),
    defaultValues: {
      currentPassword: '',
      newPassword: '',
      confirmPassword: '',
    },
  })
  const policy = usePasswordPolicy(),
    me = useMe()
  const invalid =
    !policy.data ||
    passwordRules(me.user.username, form.watch('newPassword'), policy.data).length > 0
  return (
    <AuthFrame title={t('auth.changeTitle')} subtitle={t('auth.changeHelp')}>
      <form
        onSubmit={form.handleSubmit((value) =>
          state.run(async () => {
            if (invalid) return
            await api('/auth/change-password', 'POST', {
              currentPassword: value.currentPassword,
              newPassword: value.newPassword,
            })
            cache.clear()
            const me = await api<Me>('/auth/me')
            cache.setQueryData(['me'], me)
            navigate(redirectTarget, { replace: true })
          }),
        )}
        noValidate
      >
        <ErrorNotice error={state.error} />
        {(['currentPassword', 'newPassword', 'confirmPassword'] as const).map((name) => (
          <Field
            key={name}
            label={t('auth.' + name)}
            error={form.formState.errors[name]?.message}
          >
            <Input
              type="password"
              autoComplete={name === 'currentPassword' ? 'current-password' : 'new-password'}
              {...form.register(name)}
            />
          </Field>
        ))}
        <PasswordRules
          username={me.user.username}
          password={form.watch('newPassword')}
          policy={policy}
        />
        <Button type="submit" className="full-width" disabled={state.pending || invalid}>
          {t(state.pending ? 'common.loading' : 'auth.change')}
        </Button>
      </form>
      <Button
        variant="ghost"
        className="full-width"
        disabled={state.pending}
        onClick={() =>
          void state.run(async () => {
            await api('/auth/logout', 'POST')
            cache.clear()
            navigate('/login', { replace: true })
          })
        }
      >
        {t('common.logout')}
      </Button>
    </AuthFrame>
  )
}
function AuthFrame({
  title,
  subtitle,
  children,
}: {
  title: string
  subtitle: string
  children: React.ReactNode
}) {
  const { t } = useTranslation()
  return (
    <main className="auth-page">
      <div className="auth-brand">
        <ShieldCheck size={28} />
        <span>{t('brand')}</span>
      </div>
      <section className="auth-card">
        <div className="auth-heading">
          <h1>{title}</h1>
          <p className="muted">{subtitle}</p>
        </div>
        {children}
      </section>
      <Link className="auth-footer" to="/">
        {t('brand.tagline')}
      </Link>
    </main>
  )
}
