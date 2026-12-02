import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  ArrowUpRight,
  Boxes,
  Check,
  Database,
  Layers3,
  Search,
  UserRound,
  Users,
  Fingerprint,
  Clock3,
  Zap,
} from 'lucide-react'
import { useMe } from '../lib/auth'
import { ChangeOverview } from '../components/change-overview'
import { DeviceOverview } from '../components/device-overview'
import { Button } from '../components/ui/button'
import { Badge, EmptyState, PageHeader } from '../components/shared'
import { Permission } from '../components/permission'
export function HomePage() {
  const { t } = useTranslation(),
    me = useMe()
  return (
    <>
      <PageHeader title={t('home.title')} description={t('home.subtitle')} />
      <section className="welcome-card">
        <div>
          <div className="welcome-head">
            <h2>
              {t('home.welcome', {
                name: me.user.displayName || me.user.username,
              })}
            </h2>
            <Badge tone="good">
              <Check size={12} />
              {t('home.ready')}
            </Badge>
          </div>
          <p>{t('home.readyHelp')}</p>
        </div>
        <div className="welcome-actions">
          <Permission permissions={me.permissions} required="data:search">
            <Button asChild size="sm" variant="outline">
              <Link to="/data-search">
                <Database size={14} />
                {t('nav.dataSearch')}
              </Link>
            </Button>
          </Permission>
          <Permission permissions={me.permissions} required="query:execute">
            <Button asChild size="sm" variant="outline">
              <Link to="/query">
                <Search size={14} />
                {t('nav.query')}
              </Link>
            </Button>
          </Permission>
          <Permission permissions={me.permissions} required="change:create">
            <Button asChild size="sm">
              <Link to="/response">
                <Zap size={14} />
                {t('nav.response')}
              </Link>
            </Button>
          </Permission>
        </div>
      </section>
      <DeviceOverview />
      <ChangeOverview />
      <section className="section">
        <div className="section-heading">
          <h2>{t('home.getStarted')}</h2>
        </div>
        <div className="quick-grid">
          <Permission permissions={me.permissions} required="data:search">
            <QuickLink
              to="/data-search"
              title={t('nav.dataSearch')}
              description={t('data.subtitle')}
              icon={<Database size={18} />}
            />
          </Permission>
          <Permission permissions={me.permissions} required="change:create">
            <QuickLink
              to="/response"
              title={t('nav.response')}
              description={t('governance.responseHelp')}
              icon={<Zap size={18} />}
            />
          </Permission>
          <Permission permissions={me.permissions} required="device:read">
            <QuickLink
              to="/devices"
              title={t('nav.devices')}
              description={t('devices.subtitle')}
              icon={<Layers3 size={18} />}
            />
          </Permission>
          <Permission permissions={me.permissions} required="package:read">
            <QuickLink
              to="/packages?tab=catalog"
              title={t('nav.packages')}
              description={t('catalog.subtitle')}
              icon={<Boxes size={18} />}
            />
          </Permission>
          <Permission permissions={me.permissions} required="user:manage">
            <QuickLink
              to="/iam?tab=users"
              title={t('users.title')}
              description={t('home.usersHelp')}
              icon={<Users size={18} />}
            />
          </Permission>
          <Permission permissions={me.permissions} required="audit:read">
            <QuickLink
              to="/audit"
              title={t('nav.audit')}
              description={t('home.auditHelp')}
              icon={<Fingerprint size={18} />}
            />
          </Permission>
          {!me.permissions.includes('data:search') && (
            <QuickLink
              to="/profile"
              title={t('profile.title')}
              description={t('home.profileHelp')}
              icon={<UserRound size={18} />}
            />
          )}
        </div>
      </section>
      <section className="card account-strip" aria-label={t('home.account')}>
        <div>
          <span>{t('home.account')}</span>
          <strong>{me.user.username}</strong>
        </div>
        <div>
          <span>{t('home.access')}</span>
          <strong>{me.permissions.length.toString().padStart(2, '0')}</strong>
          <span className="muted account-help">{t('home.accessHelp')}</span>
        </div>
        <div>
          <span>{t('home.scope')}</span>
          <strong>
            {me.scope.all
              ? t('common.unrestricted')
              : t('home.scopeCount', { count: me.scope.selectors.length })}
          </strong>
        </div>
      </section>
    </>
  )
}
function QuickLink({
  to,
  title,
  description,
  icon,
}: {
  to: string
  title: string
  description: string
  icon: React.ReactNode
}) {
  return (
    <Link to={to} className="card quick-link">
      <div className="quick-icon">{icon}</div>
      <h3>
        {title}
        <ArrowUpRight size={16} />
      </h3>
      <p className="muted">{description}</p>
    </Link>
  )
}
export function ComingSoon({ label }: { label: string }) {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t('nav.' + label)} />
      <div className="card coming-soon">
        <Clock3 size={36} strokeWidth={1.5} />
        <h2>{t('common.comingSoon')}</h2>
        <p className="muted">{t('common.comingSoonHelp')}</p>
        <Button asChild variant="outline">
          <Link to="/profile">{t('common.openProfile')}</Link>
        </Button>
      </div>
    </>
  )
}
export function AccessDenied() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t('common.noAccess')} />
      <EmptyState
        title={t('common.noAccess')}
        description={t('common.noAccessHelp')}
      >
        <Button asChild variant="outline">
          <Link to="/">{t('common.backHome')}</Link>
        </Button>
      </EmptyState>
    </>
  )
}
