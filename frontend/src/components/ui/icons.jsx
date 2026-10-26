function SvgIcon({ className = 'size-5', children, ...props }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      aria-hidden="true"
      focusable="false"
      {...props}
    >
      {children}
    </svg>
  )
}

export function XIcon(props) {
  return (
    <SvgIcon {...props}>
      <path d="M6 6l12 12M18 6L6 18" />
    </SvgIcon>
  )
}

export function AlertCircleIcon(props) {
  return (
    <SvgIcon {...props}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7.5v5" />
      <path d="M12 16.25h.01" />
    </SvgIcon>
  )
}

export function CheckCircleIcon(props) {
  return (
    <SvgIcon {...props}>
      <circle cx="12" cy="12" r="9" />
      <path d="M8 12.25l2.5 2.5L16 9.5" />
    </SvgIcon>
  )
}

export function InfoCircleIcon(props) {
  return (
    <SvgIcon {...props}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11v5" />
      <path d="M12 7.75h.01" />
    </SvgIcon>
  )
}

export function WarningIcon(props) {
  return (
    <SvgIcon {...props}>
      <path d="M12 4.5L21 19H3L12 4.5z" />
      <path d="M12 9.5v4" />
      <path d="M12 16.5h.01" />
    </SvgIcon>
  )
}

export function InboxIcon(props) {
  return (
    <SvgIcon {...props}>
      <path d="M4 5.5h16v13H4z" />
      <path d="M4 13h4l1.5 2.5h5L16 13h4" />
    </SvgIcon>
  )
}
