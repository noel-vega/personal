import { queryClient } from "#/lib/react-query"
import { useMutation } from "@tanstack/react-query"
import { createExpense } from "./api"

export function useCreateExpenseMutation() {
  return useMutation({
    mutationFn: createExpense,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['expenses'] })
    },
  })
}