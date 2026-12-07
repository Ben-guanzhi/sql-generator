import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'

// 配置dayjs
dayjs.locale('zh-cn')

/**
 * 格式化日期
 * @param date 日期
 * @param format 格式
 * @returns 格式化后的日期字符串
 */
export const formatDate = (date: Date | string | number, format: string = 'YYYY-MM-DD'): string => {
  return dayjs(date).format(format)
}

/**
 * 格式化日期时间
 * @param date 日期
 * @param format 格式
 * @returns 格式化后的日期时间字符串
 */
export const formatDateTime = (date: Date | string | number, format: string = 'YYYY-MM-DD HH:mm:ss'): string => {
  return dayjs(date).format(format)
}

/**
 * 获取相对时间
 * @param date 日期
 * @returns 相对时间字符串
 */
export const getRelativeTime = (date: Date | string | number): string => {
  const now = dayjs()
  const target = dayjs(date)
  const diffMinutes = now.diff(target, 'minute')
  const diffHours = now.diff(target, 'hour')
  const diffDays = now.diff(target, 'day')

  if (diffMinutes < 1) {
    return '刚刚'
  } else if (diffMinutes < 60) {
    return `${diffMinutes}分钟前`
  } else if (diffHours < 24) {
    return `${diffHours}小时前`
  } else if (diffDays < 30) {
    return `${diffDays}天前`
  } else {
    return formatDate(date)
  }
}

/**
 * 计算两个日期之间的天数
 * @param startDate 开始日期
 * @param endDate 结束日期
 * @returns 天数
 */
export const getDaysBetween = (startDate: Date | string | number, endDate: Date | string | number): number => {
  const start = dayjs(startDate)
  const end = dayjs(endDate)
  return end.diff(start, 'day')
}

/**
 * 获取当月的第一天
 * @returns 当月第一天
 */
export const getFirstDayOfMonth = (): Date => {
  return dayjs().startOf('month').toDate()
}

/**
 * 获取当月的最后一天
 * @returns 当月最后一天
 */
export const getLastDayOfMonth = (): Date => {
  return dayjs().endOf('month').toDate()
}