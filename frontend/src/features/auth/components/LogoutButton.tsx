import { useNavigate } from 'react-router-dom'

import { Button } from '@/components/ui/button'

import { useLogout } from '../hooks/useLogout'

export function LogoutButton() {
  const navigate = useNavigate()
  const { logout, isPending, errorMessage } = useLogout()

  return (
    <div className="flex flex-col items-end gap-1">
      <Button
        variant="neutral"
        size="sm"
        disabled={isPending}
        onClick={() =>
          logout({
            onSuccess: () => navigate('/login', { replace: true }),
          })
        }
      >
        {isPending ? 'Keluar…' : 'Keluar'}
      </Button>
      {errorMessage ? (
        <p role="alert" className="text-xs text-destructive">
          {errorMessage}
        </p>
      ) : null}
    </div>
  )
}
