import { cn } from '../../lib/cn'
import { EmptyState, ErrorState, Skeleton } from './States'

const alignClasses = {
  left: 'text-left',
  center: 'text-center',
  right: 'text-right',
}

/** columns: [{ key, header, render?(row, index), align?, className?, headerClassName? }] */
export function Table({
  columns = [],
  rows = [],
  rowKey = 'id',
  loading = false,
  error = false,
  onRetry,
  emptyProps = { title: 'Belum ada data' },
  onRowClick,
  caption,
  skeletonRows = 5,
  className,
}) {
  const colSpan = Math.max(columns.length, 1)
  const errorDescription =
    typeof error === 'string' ? error : error instanceof Error ? error.message : undefined

  const getRowKey = (row, index) =>
    typeof rowKey === 'function' ? rowKey(row, index) : (row?.[rowKey] ?? index)

  return (
    <div className={cn('overflow-x-auto', className)}>
      <table className="w-full border-collapse text-left text-body" aria-busy={loading || undefined}>
        {caption ? <caption className="sr-only">{caption}</caption> : null}
        <thead>
          <tr className="border-b border-line bg-page/60">
            {columns.map((column) => (
              <th
                key={column.key}
                scope="col"
                className={cn(
                  'whitespace-nowrap px-4 py-3 text-caption font-semibold uppercase tracking-wide text-muted',
                  alignClasses[column.align ?? 'left'],
                  column.headerClassName,
                  column.className,
                )}
              >
                {column.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {loading ? (
            Array.from({ length: skeletonRows }, (_, rowIndex) => (
              <tr key={`skeleton-${rowIndex}`} className="border-b border-line last:border-0">
                {columns.map((column) => (
                  <td key={column.key} className="px-4 py-4">
                    <Skeleton className="h-4 w-3/4" />
                  </td>
                ))}
              </tr>
            ))
          ) : error ? (
            <tr>
              <td colSpan={colSpan} className="px-4 py-4">
                <ErrorState className="py-6" description={errorDescription} onRetry={onRetry} />
              </td>
            </tr>
          ) : rows.length === 0 ? (
            <tr>
              <td colSpan={colSpan} className="px-4 py-4">
                <EmptyState className="py-6" {...emptyProps} />
              </td>
            </tr>
          ) : (
            rows.map((row, rowIndex) => (
              <tr
                key={getRowKey(row, rowIndex)}
                onClick={onRowClick ? () => onRowClick(row, rowIndex) : undefined}
                onKeyDown={
                  onRowClick
                    ? (event) => {
                        if (event.key === 'Enter' || event.key === ' ') {
                          event.preventDefault()
                          onRowClick(row, rowIndex)
                        }
                      }
                    : undefined
                }
                tabIndex={onRowClick ? 0 : undefined}
                className={cn(
                  'border-b border-line last:border-0',
                  onRowClick &&
                    'cursor-pointer hover:bg-brand-softer focus-visible:bg-brand-soft focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand',
                )}
              >
                {columns.map((column) => (
                  <td
                    key={column.key}
                    className={cn(
                      'whitespace-nowrap px-4 py-3.5 align-middle text-ink',
                      alignClasses[column.align ?? 'left'],
                      column.className,
                    )}
                  >
                    {column.render ? column.render(row, rowIndex) : row?.[column.key]}
                  </td>
                ))}
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  )
}
