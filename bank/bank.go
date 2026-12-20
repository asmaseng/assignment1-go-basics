package bank

import "fmt"

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number string, holder string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       balance,
		Transactions:  []Transaction{},
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	b.Balance += amount

	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Deposit",
		Amount: amount,
	})

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount

	b.Transactions = append(b.Transactions, Transaction{
		Type:   "Withdrawal",
		Amount: amount,
	})

	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) ListTransactions() {
	fmt.Println("\n=== Transaction History ===")

	if len(b.Transactions) == 0 {
		fmt.Println("No transactions found.")
		return
	}

	for _, transaction := range b.Transactions {
		fmt.Printf("%s: %.2f\n", transaction.Type, transaction.Amount)
	}
}

func Run() {
	account := NewBankAccount("1001", "Alex", 0)

	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}

		case 2:
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scanln(&amount)

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}

		case 3:
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case 4:
			account.ListTransactions()

		case 0:
			return

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
