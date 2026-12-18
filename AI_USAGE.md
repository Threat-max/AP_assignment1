# AI usage

Tool: Claude (Anthropic)

What I wrote myself (with Claude explaining step by step):
- library/library.go: Book, Library, AddBook, BorrowBook, ReturnBook, ListBooks
- library/menu.go: menu loop, readline helper, case 1
- shapes, company, bank packages

What Claude gave me as ready code (I read it, ran it and can explain it):
- library/menu.go cases 2-4, main.go

Claude also explained Go concepts with examples: interfaces,
pointer receivers, maps, errors, automatic semicolons.

I tested every menu option myself with go run .
