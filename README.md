# 🌙 Lune Programming Language

**Lune** is a custom, lightweight programming language implemented from scratch in **Go**. It features a full pipeline consisting of a lexical analyzer, parser, bytecode compiler, and a virtual machine (VM) runtime.

---

## ✨ Features

- **Lexer & Parser:** Tokenizes input and constructs abstract syntax trees (AST) for custom grammar.
- **Bytecode Compiler:** Compiles high-level language constructs into custom bytecode instructions.
- **Virtual Machine (VM):** Fast stack-based execution runtime to evaluate and execute bytecode instructions.
- **Native Go Tooling:** Zero third-party dependencies; uses only Go's standard library.

---

## 📂 Architecture & Pipeline

```text
Source Code (.lune)
       │
       ▼
 ┌───────────┐
 │   Lexer   │  ──▶  Token Stream
 └───────────┘
       │
       ▼
 ┌───────────┐
 │  Parser   │  ──▶  Abstract Syntax Tree (AST)
 └───────────┘
       │
       ▼
 ┌───────────┐
 │ Compiler  │  ──▶  Bytecode Instructions
 └───────────┘
       │
       ▼
 ┌───────────┐
 │    VM     │  ──▶  Program Output / Execution
 └───────────┘
```

```
lune/
├── bytecode/
│   └── instruction.go   # Opcode definitions and instruction set
├── compiler/
│   └── compiler.go      # AST to bytecode compilation logic
├── lexer/
│   └── lexer.go         # Source code tokenization
├── parser/
│   └── parser.go        # Grammar rules and AST generation
├── vm/
│   └── vm.go            # Stack-based bytecode virtual machine
├── main.lune            # Sample Lune program script
├── main.go              # CLI runner and execution entrypoint
└── go.mod               # Go module definition
```
