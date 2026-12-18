export default definePageConfig({
  navigationBarTitleText: process.env.TARO_ENV === 'h5' ? '量潮云 Lite' : '应用',
  enablePullDownRefresh: true
})
