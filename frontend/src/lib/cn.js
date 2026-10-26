import { clsx } from 'clsx'
import { extendTailwindMerge } from 'tailwind-merge'


const twMerge = extendTailwindMerge({
  extend: {
    classGroups: {
      'font-size': [{ text: ['display', 'h1', 'h2', 'h3', 'body', 'small', 'caption'] }],
    },
  },
})

export function cn(...inputs) {
  return twMerge(clsx(inputs))
}
