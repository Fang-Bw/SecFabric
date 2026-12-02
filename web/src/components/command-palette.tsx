import { useEffect, useId, useRef, useState } from 'react'
import { Command, X, type LucideIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from './ui/button'
import { Dialog } from './ui/dialog'

export interface CommandItem {
  path: string
  label: string
  icon: LucideIcon
}

// Mounted only while open, so each invocation starts with an empty search and
// the first available option. DOM focus stays on the editable combobox.
export function CommandPalette({
  actions,
  destinations,
  onClose,
  onSelect,
}: {
  actions: CommandItem[]
  destinations: CommandItem[]
  onClose: () => void
  onSelect: (path: string) => void
}) {
  const { t } = useTranslation()
  const id = useId()
  const input = useRef<HTMLInputElement>(null)
  const [search, setSearch] = useState('')
  const [active, setActive] = useState(0)
  const matches = (item: CommandItem) =>
    item.label.toLocaleLowerCase().includes(search.toLocaleLowerCase())
  const groups = [
    { label: t('command.actions'), items: actions.filter(matches) },
    { label: t('command.pages'), items: destinations.filter(matches) },
  ]
  const options = groups.flatMap((group) => group.items)
  const selected = Math.min(active, options.length - 1)
  const optionId = (index: number) => `${id}-option-${index}`
  const activeId = selected < 0 ? undefined : optionId(selected)
  useEffect(() => {
    if (activeId)
      document.getElementById(activeId)?.scrollIntoView?.({ block: 'nearest' })
  }, [activeId, search])
  const filter = (value: string) => {
    setSearch(value)
    setActive(0)
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      title={t('nav.command')}
    >
      <div className="command-search">
        <Command size={18} aria-hidden="true" />
        <input
          ref={input}
          role="combobox"
          aria-label={t('nav.search')}
          aria-expanded="true"
          aria-haspopup="listbox"
          aria-autocomplete="list"
          aria-controls={`${id}-list`}
          aria-activedescendant={activeId}
          value={search}
          onChange={(event) => filter(event.target.value)}
          onKeyDown={(event) => {
            if (event.nativeEvent.isComposing || !options.length) return
            if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
              event.preventDefault()
              setActive(
                (selected +
                  (event.key === 'ArrowDown' ? 1 : -1) +
                  options.length) %
                  options.length,
              )
            }
            if (event.key === 'Enter') {
              event.preventDefault()
              onSelect(options[selected].path)
            }
          }}
          placeholder={t('nav.search')}
          autoFocus
        />
        {search && (
          <Button
            size="icon"
            variant="ghost"
            aria-label={t('common.close')}
            onClick={() => {
              filter('')
              input.current?.focus()
            }}
          >
            <X size={16} />
          </Button>
        )}
      </div>
      <div
        className="command-results"
        role="listbox"
        id={`${id}-list`}
        aria-label={t('nav.command')}
      >
        {groups
          .filter((group) => group.items.length > 0)
          .map((group) => (
            <div
              className="command-group"
              role="group"
              aria-label={group.label}
              key={group.label}
            >
              <p className="muted" aria-hidden="true">
                {group.label}
              </p>
              {group.items.map((item) => {
                const index = options.indexOf(item)
                return (
                  <Button
                    key={item.path}
                    id={optionId(index)}
                    role="option"
                    aria-selected={selected === index}
                    tabIndex={-1}
                    variant="ghost"
                    onMouseMove={() => setActive(index)}
                    onMouseDown={(event) => event.preventDefault()}
                    onClick={() => onSelect(item.path)}
                  >
                    <item.icon size={18} aria-hidden="true" />
                    {item.label}
                  </Button>
                )
              })}
            </div>
          ))}
      </div>
      {options.length === 0 && (
        <p className="empty-state muted" role="status">
          {t('nav.noResults')}
        </p>
      )}
    </Dialog>
  )
}
