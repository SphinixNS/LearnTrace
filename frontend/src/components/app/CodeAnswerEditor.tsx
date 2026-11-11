import { useMemo, useRef } from 'react'
import CodeMirror, { type ReactCodeMirrorProps } from '@uiw/react-codemirror'
import { python } from '@codemirror/lang-python'
import { sql } from '@codemirror/lang-sql'

type EditorView = Parameters<
  NonNullable<ReactCodeMirrorProps['onCreateEditor']>
>[0]

type CodeAnswerEditorProps = {
  value: string
  language: 'python' | 'sql'
  readOnly: boolean
  onChange: (value: string) => void
  onPasteText: (text: string, from: number, to: number) => void
  onDropText: (text: string, from: number, to: number) => void
  onBlur: () => void
  onFocus: () => void
}

export function CodeAnswerEditor({
  value,
  language,
  readOnly,
  onChange,
  onPasteText,
  onDropText,
  onBlur,
  onFocus,
}: CodeAnswerEditorProps) {
  const viewRef = useRef<EditorView | null>(null)
  const extensions = useMemo(
    () => [language === 'sql' ? sql() : python()],
    [language],
  )

  const selection = () => {
    const range = viewRef.current?.state.selection.main
    return range ? [range.from, range.to] as const : [0, 0] as const
  }

  return (
    <div
      className="min-h-[340px] overflow-hidden rounded-[10px] bg-[#17231e] text-[#d8e8e1] [&_.cm-editor]:min-h-[340px] [&_.cm-editor]:bg-[#17231e] [&_.cm-editor]:text-[#d8e8e1] [&_.cm-gutters]:border-r [&_.cm-gutters]:border-[#2c3c35] [&_.cm-gutters]:bg-[#17231e] [&_.cm-gutters]:text-[#63746c] [&_.cm-line]:leading-[1.48] [&_.cm-scroller]:font-mono [&_.cm-scroller]:text-[13px]"
      onBlur={onBlur}
      onFocus={onFocus}
      onPasteCapture={(event) => {
        const [from, to] = selection()
        onPasteText(event.clipboardData.getData('text/plain'), from, to)
      }}
      onDropCapture={(event) => {
        const from =
          viewRef.current?.posAtCoords({
            x: event.clientX,
            y: event.clientY,
          }) ?? selection()[0]
        onDropText(event.dataTransfer.getData('text/plain'), from, from)
      }}
    >
      <CodeMirror
        basicSetup={{ lineNumbers: true }}
        editable={!readOnly}
        extensions={extensions}
        onChange={onChange}
        onCreateEditor={(view) => {
          viewRef.current = view
        }}
        readOnly={readOnly}
        theme="dark"
        value={value}
      />
    </div>
  )
}
