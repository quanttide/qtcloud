import { View, Text } from '@tarojs/components'

import { isLive, statusLabel, type LiteApp } from '../models/app'
import AppMark from './AppMark'

interface FeatureCardProps {
  app: LiteApp
  onOpen: (app: LiteApp) => void
}

export default function FeatureCard({ app, onOpen }: FeatureCardProps) {
  const live = isLive(app)
  const actionText = process.env.TARO_ENV === 'h5' ? '打开' : '复制链接'
  return (
    <View
      className={live ? 'featureItem' : 'featureItem featureItemPlanned'}
      hoverClass='tap-hover'
      onClick={() => onOpen(app)}
    >
      <AppMark id={app.id} name={app.name} />
      <View className='featureBody'>
        <View className='featureHead'>
          <Text className='featureName'>{app.name}</Text>
          <Text className={live ? 'featureStatus statusLive' : 'featureStatus statusPlanned'}>
            {statusLabel(app.status)}
          </Text>
        </View>
        <Text className='featureDesc'>{app.description || '暂无说明'}</Text>
        <Text className={live ? 'featureAction' : 'featureAction featureActionMuted'}>
          {live ? `${actionText} ›` : '暂未开放'}
        </Text>
      </View>
    </View>
  )
}
