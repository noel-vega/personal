import { createFileRoute } from '@tanstack/react-router'
import { useEffect, useState } from 'react'

export const Route = createFileRoute('/')({ component: Home })

function Home() {
  const [expenses, setExpenses] = useState<any[]>()
  useEffect(() => {
    async function fetchExpenses() {

      const response = await fetch("/api/expenses")
      const data = await response.json()
      setExpenses(data)
    }
    fetchExpenses()
  }, [])
  return (
    <div className="p-8">
      <h1 className="text-4xl font-bold">Expenses</h1>
      <ul>
        {expenses?.map(expense => {
          return <li>{expense.name}</li>
        })}
      </ul>
    </div>
  )
}
