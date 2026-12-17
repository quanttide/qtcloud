import Taro from '@tarojs/taro'
import { View, Text, ScrollView, Image } from '@tarojs/components'

import { parseInline, parseMarkdown, type InlineToken } from '../utils/markdown'
import './MarkdownView.scss'

interface MarkdownViewProps {
  content: string
}

function copyCode(code: string) {
  Taro.setClipboardData({ data: code })
    .then(() => {
      Taro.showToast({ title: '代码已复制', icon: 'none' })
    })
    .catch(() => {
      Taro.showToast({ title: '复制失败，请长按选择代码', icon: 'none' })
    })
}

function InlineText({ text, className }: { text: string; className?: string }) {
  const tokens: InlineToken[] = parseInline(text)
  return (
    <Text className={className}>
      {tokens.map((token, index) => {
        if (token.type === 'bold') {
          return (
            <Text key={index} className='mdBold'>
              {token.text}
            </Text>
          )
        }
        if (token.type === 'code') {
          return (
            <Text key={index} className='mdInlineCode'>
              {token.text}
            </Text>
          )
        }
        if (token.type === 'link') {
          return (
            <Text key={index} className='mdLink'>
              {token.text}
              {token.url && token.url !== token.text ? `（${token.url}）` : ''}
            </Text>
          )
        }
        return <Text key={index}>{token.text}</Text>
      })}
    </Text>
  )
}

export default function MarkdownView({ content }: MarkdownViewProps) {
  const blocks = parseMarkdown(content)
  if (blocks.length === 0) {
    return <Text className='mdEmpty'>（空资源）</Text>
  }
  return (
    <View className='markdownView'>
      {blocks.map((block, index) => {
        if (block.type === 'heading') {
          const level = Math.min(block.level, 4)
          return (
            <View key={index} className={`mdHeading mdHeading${level}`}>
              <InlineText text={block.text} />
            </View>
          )
        }
        if (block.type === 'code') {
          return (
            <View key={index} className='mdCodeWrap'>
              <View className='mdCodeHeader'>
                <Text className='mdCodeLang'>{block.language || 'text'}</Text>
                <Text className='mdCodeCopy' onClick={() => copyCode(block.code)}>
                  复制
                </Text>
              </View>
              <ScrollView scrollX className='mdCodeBlock'>
                <Text className='mdCodeText'>{block.code || ' '}</Text>
              </ScrollView>
            </View>
          )
        }
        if (block.type === 'quote') {
          return (
            <View key={index} className='mdQuote'>
              <InlineText text={block.text} />
            </View>
          )
        }
        if (block.type === 'list') {
          return (
            <View key={index} className='mdList'>
              {block.items.map((item, itemIndex) => (
                <View key={itemIndex} className='mdListItem'>
                  <Text className='mdListMarker'>
                    {block.ordered ? `${itemIndex + 1}.` : '•'}
                  </Text>
                  <View className='mdListBody'>
                    <InlineText text={item} className='mdListText' />
                  </View>
                </View>
              ))}
            </View>
          )
        }
        if (block.type === 'divider') {
          return <View key={index} className='mdDivider' />
        }
        if (block.type === 'image') {
          return (
            <Image
              key={index}
              className='mdImage'
              src={block.url}
              mode='widthFix'
            />
          )
        }
        if (block.type === 'table') {
          return (
            <ScrollView key={index} scrollX className='mdTableWrap'>
              <View className='mdTable'>
                <View className='mdTableRow mdTableHead'>
                  {block.header.map((cell, cellIndex) => (
                    <View key={cellIndex} className='mdTableCell'>
                      <InlineText text={cell} className='mdTableText mdBold' />
                    </View>
                  ))}
                </View>
                {block.rows.map((row, rowIndex) => (
                  <View key={rowIndex} className='mdTableRow'>
                    {row.map((cell, cellIndex) => (
                      <View key={cellIndex} className='mdTableCell'>
                        <InlineText text={cell} className='mdTableText' />
                      </View>
                    ))}
                  </View>
                ))}
              </View>
            </ScrollView>
          )
        }
        return (
          <View key={index} className='mdParagraph'>
            <InlineText text={block.text} className='mdParagraphText' />
          </View>
        )
      })}
    </View>
  )
}
