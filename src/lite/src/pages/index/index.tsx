import { View, Text } from '@tarojs/components'
import Taro, { useLoad } from '@tarojs/taro'
import './index.scss'

type Feature = {
  name: string
  description: string
  url: string
  status: string
}

/** 功能列表：身份云排最前（账号是进任何云的入口），其后课程云、众包云、营销云、组织云、学习云、产品云、执行云、支付云、客服云九个 Lite 并列 */
const features: Feature[] = [
  {
    name: '身份云 Lite',
    description: '自己的账号：登录后看昵称、用户名、手机号、邮箱，改昵称改密码',
    url: 'https://lite.auth.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '课程云 Lite',
    description: '课程清单：通识课程与领域课程，标着上线状态',
    url: 'https://lite.course.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '众包云 Lite',
    description: '任务库存：可接任务清单与任务模板，标着两把尺',
    url: 'https://lite.crowd.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '营销云 Lite',
    description: '营销清单：画像、内容、渠道与活动，标着在发与上线状态',
    url: 'https://lite.market.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '组织云 Lite',
    description: '组织查表：谁在什么位子上，首屏即名单',
    url: 'https://lite.org.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '学习云 Lite',
    description: '学员作品：每位作者一个入口，列出全部作品与学习记录',
    url: 'https://lite.learn.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '产品云 Lite',
    description: '手机上的只读镜像，不放任何会改变状态的操作',
    url: 'https://lite.product.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '执行云 Lite',
    description: '执行清单：各业务线按周推进的任务与目标，标着达成状态',
    url: 'https://lite.execute.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '支付云 Lite',
    description: '商品与价格：当前在售商品，价格取自支付契约',
    url: 'https://lite.pay.cloud.quanttide.com/',
    status: '已上线',
  },
  {
    name: '客服云 Lite',
    description: '解决方案检索：输入关键词找答案，找不到再发给支持同事',
    url: 'https://lite.support.quanttide.com/',
    status: '已上线',
  },
]

function openFeature(url: string) {
  if (process.env.TARO_ENV === 'h5') {
    window.open(url, '_blank')
    return
  }
  // 小程序不能直接跳外部域名：复制链接，提示浏览器打开
  Taro.setClipboardData({ data: url })
  Taro.showToast({ title: '链接已复制，浏览器打开', icon: 'none' })
}

export default function Index() {
  useLoad(() => {
    console.log('Page loaded.')
  })

  return (
    <View className='index'>
      <View className='head'>
        <Text className='title'>量潮云 Lite</Text>
        <Text className='subtitle'>功能列表</Text>
      </View>

      <View className='featureList'>
        {features.map(feature => (
          <View
            key={feature.name}
            className='featureItem'
            onClick={() => openFeature(feature.url)}
          >
            <View className='featureHead'>
              <Text className='featureName'>{feature.name}</Text>
              <Text className='featureStatus'>{feature.status}</Text>
            </View>
            <Text className='featureDesc'>{feature.description}</Text>
            <Text className='featureUrl'>{feature.url}</Text>
          </View>
        ))}
      </View>
    </View>
  )
}
