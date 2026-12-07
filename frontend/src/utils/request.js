import axios from 'axios'
import { getToken, removeToken } from './auth'
import { ElMessage } from 'element-plus'
import router from '../router'

// 创建axios实例
const service = axios.create({
    baseURL: 'http://localhost:8080/api',
    timeout: 5000
})

// 请求拦截器
service.interceptors.request.use(
    config => {
        // 添加token
        if (getToken()) {
            config.headers['Authorization'] = `Bearer ${getToken()}`
        }
        return config
    },
    error => {
        console.error('请求错误:', error)
        return Promise.reject(error)
    }
)

// 响应拦截器
service.interceptors.response.use(
    response => {
        const res = response.data
        if (res.code !== 200) {
            ElMessage.error(res.msg || '请求失败')
            // token失效
            if (res.code === 401) {
                removeToken()
                router.push('/login')
            }
            return Promise.reject(res)
        }
        return res
    },
    error => {
        console.error('响应错误:', error)
        ElMessage.error('服务器错误，请稍后重试')
        return Promise.reject(error)
    }
)

export default service