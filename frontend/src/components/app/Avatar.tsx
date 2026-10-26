export function Avatar({ children }: { children: string }) {
  return (
    <div className="flex h-[34px] w-[34px] shrink-0 items-center justify-center rounded-full bg-brand-soft font-heading text-[10px] font-extrabold text-brand">
      {children}
    </div>
  )
}
