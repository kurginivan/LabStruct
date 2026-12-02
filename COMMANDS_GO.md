# Команды для проверки Go-версии

Go-программа принимает те же параметры и поддерживает те же команды структур,
что и C++:

```bash
go run . --file ПУТЬ_К_ФАЙЛУ --query 'КОМАНДА имя аргументы'
```

Перейди в каталог `go` и выполняй команды каждой секции последовательно.
Внутри секции используй один и тот же файл, чтобы программа загрузила
сохранённое состояние. Для повторного запуска выбери новое имя файла:
команды `CREATE` не очищают уже существующие структуры.

Go поддерживает массив, односвязный и двусвязный списки, стек, очередь и
AVL-дерево.

## Массив

```bash
go run . --file ../go-array-test.data --query 'MCREATE arr'       # OK
go run . --file ../go-array-test.data --query 'MPUSH arr 10'      # 10
go run . --file ../go-array-test.data --query 'MPUSH arr 30'      # 30
go run . --file ../go-array-test.data --query 'MINSERT arr 1 20'  # 20
go run . --file ../go-array-test.data --query 'PRINT arr'         # [10 20 30]
go run . --file ../go-array-test.data --query 'MGET arr 1'        # 20
go run . --file ../go-array-test.data --query 'MSET arr 1 25'     # 25
go run . --file ../go-array-test.data --query 'MDEL arr 0'        # 10
go run . --file ../go-array-test.data --query 'MLEN arr'          # 2
go run . --file ../go-array-test.data --query 'PRINT arr'         # [25 30]
```

## Односвязный список

В `PUSHBEFORE`, `PUSHAFTER`, `DELBEFORE` и `DELAFTER` передаётся индекс
опорного элемента, начиная с нуля.

```bash
go run . --file ../go-singly-test.data --query 'FCREATE list1'            # OK
go run . --file ../go-singly-test.data --query 'FPUSH list1 20'            # 20
go run . --file ../go-singly-test.data --query 'FPUSHFRONT list1 10'       # 10
go run . --file ../go-singly-test.data --query 'FPUSHBACK list1 40'        # 40
go run . --file ../go-singly-test.data --query 'FPUSHBEFORE list1 2 30'    # 30
go run . --file ../go-singly-test.data --query 'FPUSHAFTER list1 1 25'     # 25
go run . --file ../go-singly-test.data --query 'PRINT list1'               # [10 20 25 30 40]
go run . --file ../go-singly-test.data --query 'FGET list1 2'              # 25
go run . --file ../go-singly-test.data --query 'FFIND list1 30'            # 3
go run . --file ../go-singly-test.data --query 'FLEN list1'                # 5
go run . --file ../go-singly-test.data --query 'FREVERSE list1'            # [40 30 25 20 10]
go run . --file ../go-singly-test.data --query 'FDELBEFORE list1 2'        # 20
go run . --file ../go-singly-test.data --query 'FDELAFTER list1 1'         # 30
go run . --file ../go-singly-test.data --query 'FDELVAL list1 25'          # TRUE
go run . --file ../go-singly-test.data --query 'FDEL list1 0'              # 10
go run . --file ../go-singly-test.data --query 'FPUSHFRONT list1 5'        # 5
go run . --file ../go-singly-test.data --query 'FDELFRONT list1'           # 5
go run . --file ../go-singly-test.data --query 'FDELBACK list1'            # 40
go run . --file ../go-singly-test.data --query 'PRINT list1'               # []
```

## Двусвязный список

```bash
go run . --file ../go-doubly-test.data --query 'LCREATE list2'                 # OK
go run . --file ../go-doubly-test.data --query 'LPUSH list2 20'                # 20
go run . --file ../go-doubly-test.data --query 'LPUSHFRONT list2 10'           # 10
go run . --file ../go-doubly-test.data --query 'LPUSHBACK list2 40'            # 40
go run . --file ../go-doubly-test.data --query 'LPUSHBEFORE list2 2 30'        # 30
go run . --file ../go-doubly-test.data --query 'LPUSHAFTER list2 1 25'         # 25
go run . --file ../go-doubly-test.data --query 'PRINT list2'                   # [10 20 25 30 40]
go run . --file ../go-doubly-test.data --query 'LGET list2 2'                 # 25
go run . --file ../go-doubly-test.data --query 'LFIND list2 30'               # 3
go run . --file ../go-doubly-test.data --query 'LLEN list2'                   # 5
go run . --file ../go-doubly-test.data --query 'LREVERSE list2'               # [40 30 25 20 10]
go run . --file ../go-doubly-test.data --query 'LDELBEFORE list2 2'           # 20
go run . --file ../go-doubly-test.data --query 'LDELAFTER list2 1'            # 30
go run . --file ../go-doubly-test.data --query 'LDELVAL list2 25'             # TRUE
go run . --file ../go-doubly-test.data --query 'LDEL list2 0'                 # 10
go run . --file ../go-doubly-test.data --query 'LPUSHFRONT list2 5'           # 5
go run . --file ../go-doubly-test.data --query 'LDELFRONT list2'              # 5
go run . --file ../go-doubly-test.data --query 'LDELBACK list2'               # 40
go run . --file ../go-doubly-test.data --query 'PRINT list2'                  # []
```

Пакетная вставка доступна только для двусвязного списка:

```bash
go run . --file ../go-doubly-bulk-test.data --query 'LPUSHMANY list 5 6'       # [5 6]
go run . --file ../go-doubly-bulk-test.data --query 'LPUSHFRONTMANY list 1 2'  # [1 2]
go run . --file ../go-doubly-bulk-test.data --query 'PRINT list'               # [1 2 5 6]
go run . --file ../go-doubly-bulk-test.data --query 'LREVERSE list'             # [6 5 2 1]
```

## Стек

```bash
go run . --file ../go-stack-test.data --query 'SCREATE stack1'  # OK
go run . --file ../go-stack-test.data --query 'SPUSH stack1 10'  # 10
go run . --file ../go-stack-test.data --query 'SPUSH stack1 20'  # 20
go run . --file ../go-stack-test.data --query 'PRINT stack1'     # [20 10]
go run . --file ../go-stack-test.data --query 'SGET stack1'      # 20
go run . --file ../go-stack-test.data --query 'SPOP stack1'      # 20
go run . --file ../go-stack-test.data --query 'PRINT stack1'     # [10]
```

## Очередь

```bash
go run . --file ../go-queue-test.data --query 'QCREATE queue1'  # OK
go run . --file ../go-queue-test.data --query 'QPUSH queue1 10' # 10
go run . --file ../go-queue-test.data --query 'QPUSH queue1 20' # 20
go run . --file ../go-queue-test.data --query 'PRINT queue1'    # [10 20]
go run . --file ../go-queue-test.data --query 'QGET queue1'     # 10
go run . --file ../go-queue-test.data --query 'QPOP queue1'     # 10
go run . --file ../go-queue-test.data --query 'PRINT queue1'    # [20]
```

## AVL-дерево

```bash
go run . --file ../go-tree-test.data --query 'TCREATE tree1'       # OK
go run . --file ../go-tree-test.data --query 'TINSERT tree1 30'   # TRUE
go run . --file ../go-tree-test.data --query 'TINSERT tree1 20'   # TRUE
go run . --file ../go-tree-test.data --query 'TINSERT tree1 10'   # TRUE
go run . --file ../go-tree-test.data --query 'PRINT tree1'        # [10 20 30]
go run . --file ../go-tree-test.data --query 'TSHOW tree1'
# Output:
# ROOT: 20 (h=2, b=0)
#     L: 10 (h=1, b=0)
#     R: 30 (h=1, b=0)
go run . --file ../go-tree-test.data --query 'TINSERT tree1 20'   # FALSE
go run . --file ../go-tree-test.data --query 'TGET tree1 20'      # TRUE
go run . --file ../go-tree-test.data --query 'TFIND tree1 10'     # TRUE
go run . --file ../go-tree-test.data --query 'TFIND tree1 99'     # FALSE
go run . --file ../go-tree-test.data --query 'ISMEMBER tree1 99'  # FALSE
go run . --file ../go-tree-test.data --query 'TDEL tree1 20'      # TRUE
go run . --file ../go-tree-test.data --query 'PRINT tree1'        # [10 30]
```
