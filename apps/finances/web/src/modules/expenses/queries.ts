import { useQuery } from "@tanstack/react-query";
import { fetchExpenses } from "./api";

export function useListExpensesQuery() {
  return useQuery({
    queryKey: ['expenses'],
    queryFn: fetchExpenses
  })
}