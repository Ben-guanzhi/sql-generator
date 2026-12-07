import { ref, reactive, computed, onMounted, watch } from 'vue'

/**
 * 表格hook
 * @param fetchData 获取数据的函数
 */
export function useTable<T>(fetchData: (params: any) => Promise<{ list: T[], total: number }>) {
  const loading = ref(false)
  const data = ref<T[]>([])
  const total = ref(0)
  
  const pagination = reactive({
    currentPage: 1,
    pageSize: 10,
    total: 0
  })

  const searchParams = reactive({})

  /**
   * 加载数据
   */
  const loadData = async () => {
    try {
      loading.value = true
      const params = {
        page: pagination.currentPage,
        pageSize: pagination.pageSize,
        ...searchParams
      }
      const result = await fetchData(params)
      data.value = result.list
      total.value = result.total
      pagination.total = result.total
    } finally {
      loading.value = false
    }
  }

  /**
   * 重置搜索参数
   */
  const resetSearch = () => {
    Object.keys(searchParams).forEach(key => {
      searchParams[key] = ''
    })
    pagination.currentPage = 1
    loadData()
  }

  /**
   * 搜索
   */
  const search = () => {
    pagination.currentPage = 1
    loadData()
  }

  /**
   * 页码变化
   */
  const handlePageChange = (page: number) => {
    pagination.currentPage = page
    loadData()
  }

  /**
   * 每页条数变化
   */
  const handleSizeChange = (size: number) => {
    pagination.pageSize = size
    pagination.currentPage = 1
    loadData()
  }

  // 监听搜索参数变化
  watch(searchParams, () => {
    // 可以在这里添加防抖
  }, { deep: true })

  onMounted(() => {
    loadData()
  })

  return {
    loading,
    data,
    total,
    pagination,
    searchParams,
    loadData,
    resetSearch,
    search,
    handlePageChange,
    handleSizeChange
  }
}

export type UseTableReturn<T> = ReturnType<typeof useTable<T>>