import { render, screen } from '@testing-library/react'
import { it, expect } from 'vitest'
import { Permission } from './permission'
it('hides forbidden actions while allowing authenticated personal actions', () => {
  render(
    <>
      <Permission permissions={['audit:read']} required="user:manage">
        <button>Create user</button>
      </Permission>
      <Permission permissions={['audit:read']} required="audit:read">
        <button>Verify audit</button>
      </Permission>
      <Permission permissions={[]}>
        <button>My tokens</button>
      </Permission>
    </>,
  )
  expect(screen.queryByRole('button', { name: 'Create user' })).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: 'Verify audit' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'My tokens' })).toBeVisible()
})
