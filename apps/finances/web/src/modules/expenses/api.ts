import z from "zod"

const ExpenseSchema = z.object({
  id: z.string(),
  name: z.string(),
  amount: z.number(),
})

export async function fetchExpenses() {
  const response = await fetch("/api/expenses")
  const data = await response.json()
  return ExpenseSchema.array().parse(data)
}


const CreateExpenseInputSchema = z.object({
  name: z.string(),
  amount: z.number(),
})
export type CreateExpenseInput = z.infer<typeof CreateExpenseInputSchema>

export async function createExpense(expense: CreateExpenseInput) {
  await fetch("/api/expenses", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(expense),
  })
}