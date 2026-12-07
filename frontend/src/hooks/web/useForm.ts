import { ref, reactive, unref, ComputedRef } from 'vue'

/**
 * 表单hook
 * @param initialValues 初始值
 * @param validateRules 验证规则
 */
export function useForm<T extends Record<string, any>>(
  initialValues: T,
  validateRules?: Record<string, any>
) {
  const formRef = ref()
  const formData = reactive<T>({ ...initialValues })
  const loading = ref(false)

  /**
   * 重置表单
   */
  const resetForm = () => {
    Object.assign(formData, initialValues)
    formRef.value?.resetFields()
  }

  /**
   * 验证表单
   * @returns 验证结果
   */
  const validate = async (): Promise<boolean> => {
    if (!formRef.value) return false
    try {
      await formRef.value.validate()
      return true
    } catch (error) {
      return false
    }
  }

  /**
   * 提交表单
   * @param submitFn 提交函数
   * @returns 提交结果
   */
  const submitForm = async (submitFn: () => Promise<any>) => {
    if (!await validate()) return
    try {
      loading.value = true
      const result = await submitFn()
      return result
    } finally {
      loading.value = false
    }
  }

  return {
    formRef,
    formData,
    loading,
    resetForm,
    validate,
    submitForm
  }
}

export type UseFormReturn<T> = ReturnType<typeof useForm<T>>