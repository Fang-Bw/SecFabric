import type { ReactNode } from 'react'
import * as Primitive from '@radix-ui/react-dialog'
import { X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from './button'
export function Dialog({
  open,
  onOpenChange,
  title,
  description,
  children,
  wide = false,
  drawer = false,
  closable = true,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: string
  children: ReactNode
  wide?: boolean
  drawer?: boolean
  closable?: boolean
}) {
  const { t } = useTranslation()
  return (
    <Primitive.Root
      open={open}
      onOpenChange={(next) => {
        if (closable || next) onOpenChange(next)
      }}
    >
      <Primitive.Portal>
        <Primitive.Overlay className="dialog-overlay" />
        <Primitive.Content
          className={`dialog-content ${wide ? 'dialog-wide' : ''} ${drawer ? 'dialog-drawer' : ''}`}
          {...(!description ? { 'aria-describedby': undefined } : {})}
          onPointerDownOutside={(event) => {
            if (!closable) event.preventDefault()
          }}
          onEscapeKeyDown={(event) => {
            if (!closable) event.preventDefault()
          }}
        >
          <div className="dialog-heading">
            <Primitive.Title>{title}</Primitive.Title>
            {closable && (
              <Primitive.Close asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={t('common.close')}
                >
                  <X size={18} />
                </Button>
              </Primitive.Close>
            )}
          </div>
          {description && (
            <Primitive.Description className="muted dialog-description">
              {description}
            </Primitive.Description>
          )}
          {children}
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  )
}
