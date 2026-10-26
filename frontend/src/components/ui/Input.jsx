import { forwardRef, useId } from 'react'
import { cn } from '../../lib/cn'

const fieldClasses =
  'w-full rounded-control border bg-surface px-4 text-body text-ink placeholder:text-muted/70 transition-colors focus-visible:outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:bg-page disabled:text-muted'

function Field({ id, label, hint, error, className, children }) {
  return (
    <div className={cn('w-full space-y-1.5', className)}>
      {label ? (
        <label htmlFor={id} className="block text-small font-semibold text-ink">
          {label}
        </label>
      ) : null}
      {children}
      {error ? (
        <p id={`${id}-msg`} className="text-caption font-medium text-danger">
          {error}
        </p>
      ) : hint ? (
        <p id={`${id}-msg`} className="text-caption text-muted">
          {hint}
        </p>
      ) : null}
    </div>
  )
}

export const Input = forwardRef(function Input(
  { label, hint, error, className, containerClassName, id, ...props },
  ref,
) {
  const autoId = useId()
  const fieldId = id ?? autoId
  const stateClasses = error
    ? 'border-danger focus-visible:border-danger focus-visible:ring-danger/20'
    : 'border-line focus-visible:border-brand focus-visible:ring-brand/20'

  return (
    <Field id={fieldId} label={label} hint={hint} error={error} className={containerClassName}>
      <input
        {...props}
        ref={ref}
        id={fieldId}
        aria-invalid={error ? true : undefined}
        aria-describedby={error || hint ? `${fieldId}-msg` : undefined}
        className={cn(fieldClasses, 'h-input', stateClasses, className)}
      />
    </Field>
  )
})

export const Textarea = forwardRef(function Textarea(
  { label, hint, error, className, containerClassName, id, rows = 4, ...props },
  ref,
) {
  const autoId = useId()
  const fieldId = id ?? autoId
  const stateClasses = error
    ? 'border-danger focus-visible:border-danger focus-visible:ring-danger/20'
    : 'border-line focus-visible:border-brand focus-visible:ring-brand/20'

  return (
    <Field id={fieldId} label={label} hint={hint} error={error} className={containerClassName}>
      <textarea
        {...props}
        ref={ref}
        id={fieldId}
        rows={rows}
        aria-invalid={error ? true : undefined}
        aria-describedby={error || hint ? `${fieldId}-msg` : undefined}
        className={cn(fieldClasses, 'min-h-textarea py-3', stateClasses, className)}
      />
    </Field>
  )
})
