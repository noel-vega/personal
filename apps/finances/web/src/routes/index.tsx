import { useCreateExpenseMutation } from '#/modules/expenses/mutations'
import { useListExpensesQuery } from '#/modules/expenses/queries'
import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/')({ component: Home })



function Home() {
  const { data: expenses } = useListExpensesQuery()
  const createExpenseMutation = useCreateExpenseMutation()

  const handleCreateExpense = async (event: React.SubmitEvent<HTMLFormElement>) => {
    console.log("Creating expense...")
    event.preventDefault()
    const formData = new FormData(event.currentTarget)
    const name = formData.get("name") as string
    const amount = parseFloat(formData.get("amount") as string)
    createExpenseMutation.mutate({ name, amount })
  }
  return (
    <div className="p-8">
      <h1 className="text-4xl font-bold">Expenses</h1>
      <form onSubmit={handleCreateExpense}>
        <div className="flex flex-col">
          <label htmlFor="name">Name</label>
          <input type="text" id="name" name="name" className="border" />
        </div>
        <div className="flex flex-col">
          <label htmlFor="amount">Amount</label>
          <input type="number" id="amount" name="amount" className="border" />
        </div>
        <button type="submit" className="bg-blue-500 text-white px-4 py-2 rounded mt-4">Create Expense</button>
      </form>
      <ul>
        {expenses?.map(expense => {
          return <li key={expense.id}>{expense.name}</li>
        })}
      </ul>
    </div>
  )
}
