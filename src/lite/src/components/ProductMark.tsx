import { View, Text } from '@tarojs/components'

interface ProductMarkProps {
  id: string
  name: string
}

const MARKS: Record<string, { glyph: string; bg: string; fg: string }> = {
  auth: { glyph: '身', bg: '#e8f8ef', fg: '#07c160' },
  course: { glyph: '课', bg: '#e8f3ff', fg: '#1989fa' },
  data: { glyph: '数', bg: '#fff3e8', fg: '#ff976a' },
  crowd: { glyph: '众', bg: '#f3efff', fg: '#7c5cff' },
  market: { glyph: '营', bg: '#fff0f0', fg: '#ee0a24' },
  org: { glyph: '组', bg: '#e8f8ef', fg: '#07c160' },
  learn: { glyph: '学', bg: '#e8f3ff', fg: '#1989fa' },
  product: { glyph: '产', bg: '#fff3e8', fg: '#ff976a' },
  execute: { glyph: '执', bg: '#f3efff', fg: '#7c5cff' },
  pay: { glyph: '付', bg: '#fff7e0', fg: '#d48806' },
  service: { glyph: '服', bg: '#e8f3ff', fg: '#1989fa' },
}

const PALETTE = [
  { bg: '#e8f8ef', fg: '#07c160' },
  { bg: '#e8f3ff', fg: '#1989fa' },
  { bg: '#fff3e8', fg: '#ff976a' },
  { bg: '#f3efff', fg: '#7c5cff' },
]

export default function ProductMark({ id, name }: ProductMarkProps) {
  const preset = MARKS[id]
  const glyph = preset ? preset.glyph : (name.trim().slice(0, 1) || '量')
  const seed = id.split('').reduce((sum, char) => sum + char.charCodeAt(0), 0)
  const color = preset || PALETTE[seed % PALETTE.length]
  return (
    <View className='productMark' style={{ backgroundColor: color.bg }}>
      <Text className='productMarkText' style={{ color: color.fg }}>
        {glyph}
      </Text>
    </View>
  )
}
