import { useTheme } from '../hooks/useTheme'

interface TascoLogoProps {
  height?: number
  className?: string
  style?: React.CSSProperties
}

/**
 * TASCO logo that switches between dark (navy) and light (white) versions
 * based on the current theme.
 */
export default function TascoLogo({ height = 24, className, style }: TascoLogoProps) {
  const { theme } = useTheme()
  const src = theme === 'dark' ? '/tasco-logo.svg' : '/tasco-logo-dark.svg'

  return (
    <img
      src={src}
      alt="TASCO"
      className={className}
      style={{ height, ...style }}
    />
  )
}
