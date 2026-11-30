import { createTheme, type MantineColorsTuple } from '@mantine/core'

const berry: MantineColorsTuple = [
  '#fff0f2', '#ffdfe4', '#fdbcc6', '#f994a5', '#f37088',
  '#ec5272', '#e03150', '#c92a3e', '#a61e36', '#86152c',
]

const pine: MantineColorsTuple = [
  '#e9fbf2', '#d2f4e3', '#a4e8c6', '#72dba7', '#4ad08d',
  '#31c97c', '#22b26b', '#16965a', '#0b7a4a', '#005f37',
]

const gold: MantineColorsTuple = [
  '#fff9e6', '#fdf0c8', '#f9e09a', '#f4cf68', '#efc040',
  '#ecb626', '#e9c46a', '#c99a1c', '#a87f12', '#866405',
]

export const displayFont = '"Fraunces Variable", Georgia, serif'

export const theme = createTheme({
  primaryColor: 'berry',
  primaryShade: 6,
  colors: { berry, pine, gold },
  fontFamily: '"Inter Variable", Inter, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif',
  headings: { fontFamily: displayFont, fontWeight: '650' },
  defaultRadius: 'md',
  defaultGradient: { from: 'berry.5', to: 'berry.8', deg: 135 },
  components: {
    Button: { defaultProps: { radius: 'xl' } },
    Card: { defaultProps: { radius: 'lg', withBorder: true } },
    Paper: { defaultProps: { radius: 'lg' } },
    Modal: { defaultProps: { radius: 'lg', centered: true } },
  },
})
