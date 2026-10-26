import { useNavigate } from 'react-router-dom'

// Navigasi halaman + gulir ke atas (menggantikan helper `go` pada design).
export function useGo() {
  const navigate = useNavigate()
  return (path: string) => {
    navigate(path)
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}
