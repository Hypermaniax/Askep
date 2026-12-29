import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'

import { groupImporRowIssues, type ParsedImporError } from '../utils'

type ImporImportErrorsProps = {
  error: ParsedImporError
}

export function ImporImportErrors({ error }: ImporImportErrorsProps) {
  const groups = groupImporRowIssues(error.rows)

  return (
    <Alert variant="destructive">
      <AlertTitle>Import gagal</AlertTitle>
      <AlertDescription className="gap-3">
        <p>{error.summary}</p>
        {error.rows.length > 0 ? (
          <p className="text-xs font-medium">Tidak ada data yang disimpan dari file ini.</p>
        ) : null}
        {error.generalMessages.length > 0 ? (
          <ul className="flex list-disc flex-col gap-1 pl-4 text-xs">
            {error.generalMessages.map((message, index) => (
              <li key={`${index}-${message}`}>{message}</li>
            ))}
          </ul>
        ) : null}
        {groups.length > 0 ? (
          <div
            role="region"
            aria-label="Daftar error per baris"
            tabIndex={0}
            className="max-h-56 overflow-y-auto rounded-base border-2 border-border bg-card p-3 text-card-foreground"
          >
            <ul className="flex flex-col gap-3">
              {groups.map((group) => (
                <li key={group.baris}>
                  <p className="text-xs font-semibold">Baris {group.baris}</p>
                  <ul className="mt-1 flex list-disc flex-col gap-1 pl-4 text-xs">
                    {group.issues.map((issue) => (
                      <li key={`${issue.field}-${issue.message}`}>
                        <span className="font-semibold">{issue.fieldLabel}:</span> {issue.message}
                      </li>
                    ))}
                  </ul>
                </li>
              ))}
            </ul>
          </div>
        ) : null}
      </AlertDescription>
    </Alert>
  )
}
