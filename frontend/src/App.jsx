import { ToastProvider } from './components/ui'
import UiPreview from './pages/UiPreview.jsx'

// Pratinjau hanya aktif saat development atau dengan ?preview=1.
// Saat router ditambahkan, pindahkan UiPreview ke route khusus pengembangan.
const previewEnabled =
  import.meta.env.DEV || new URLSearchParams(window.location.search).has('preview')

export default function App() {
  if (!previewEnabled) {
    return (
      <main className="grid min-h-screen place-items-center bg-page px-6 text-center">
        <div>
          <h1 className="font-heading text-h1 font-bold tracking-tight text-ink">
            LearnTrace
          </h1>
          <p className="mt-2 text-body text-muted">
            Halaman pratinjau komponen tersedia saat mode pengembangan.
          </p>
        </div>
      </main>
    )
  }

  return (
    <ToastProvider>
      <UiPreview />
    </ToastProvider>
  )
}
