
# DECISIONS

## 1. Why does Library use a map and BankAccount use a slice?

In library/library.go, I use a map[string]Book because every book has a unique ID. It makes searching for a book by ID easy. In bank/bank.go, I use a slice for transactions because transactions are stored as a sequence of operations. If I used a slice for books, searching by ID would require checking every book. If I used a map for transactions, keeping their order would be less convenient.

## 2. Which method needs a pointer receiver?

In bank/bank.go, Deposit() and Withdraw() use pointer receivers. They need to change the account balance and add transactions to the slice. If I used a value receiver, changes to the account fields would affect a copy instead of the original account. I used pointer receivers so the original account is updated.

## 3. How does Company print different employee types?

In company/company.go, the Company struct stores employees in map[uint64]Employee. FullTimeEmployee and PartTimeEmployee both implement the GetDetails() method. ListEmployees() loops through the map and calls GetDetails() for each employee. Go automatically uses the correct implementation depending on the employee type.

## 4. How would you list books in the order they were added?

In library/library.go, I would add a slice of book IDs to the Library struct. When a new book is added, its ID would also be appended to that slice. Then ListAvailableBooks() could follow the ID slice instead of iterating directly over the map. This would preserve the insertion order.

## 5. What did the checkpoint reviewer find?

I completed a self-check because I did not have a classmate review my project. I tested the main menu, duplicate book IDs, borrowing unavailable books, the 3-4-5 triangle and invalid bank transactions. I checked that unsuccessful bank operations do not appear in transaction history. I corrected any problems found during my tests.
