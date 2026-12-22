# **Maki — Specifica del Linguaggio (V1)**

**Scopo del linguaggio:** Scripting personale di sistema, build e automazione (alternativa pulita a Bash e CMake per progetti C++).  
_"Maki deve solo rendere piacevole scrivere uno script di build o di automazione."_

---

# **1\. Principi di Design**

Maki è un linguaggio di scripting piccolo, leggibile e staticamente tipizzato, pensato per scrivere script di build e automazione quotidiana con il minimo attrito possibile.

- **Ergonomia da script:** esecuzione top-level senza boilerplate (`main()` non richiesto), sintassi essenziale e zero cerimonia superflua.
- **Tipizzazione statica leggera:** i tipi proteggono da errori banali negli script di build e rendono le configurazioni auto-documentanti, senza il peso dell'inferenza complessa o della gestione manuale della memoria.
- **Frontend pulito come priorità:** la qualità d'uso del linguaggio si fonda su messaggi d'errore chiari, grammatica regolare LL(1) e un `TypedProgram` ben strutturato.
- **Implementazione 100% in Go:** singolo binario `maki`, tempi di compilazione istantanei e gestione automatica della memoria tramite il runtime Go.

---

# **2\. Architettura del Compilatore e Runtime**

La pipeline è lineare e interamente scritta in Go:

```

Sorgente (.maki)
  │
  ▼

[ Lexer ]            ──► Stream di Token (con ASI sui newline e commenti //)
  │
  ▼
[ Parser (LL(1)) ]   ──► AST grezzo
  │
  ▼
[ Analisi Semantica] ──► TypedProgram (AST tipizzato + TypeRegistry + SymbolTable)
  │
  ▼
[ Tree-Walk Eval ]   ──► Esecuzione diretta
```

- Tree-Walk Interpreter: in uno script di build o automazione, la quasi totalità del tempo viene spesa aspettando processi esterni (clang++, git) e il filesystem. Un interprete tree-walk sopra un TypedProgram già validato è semplice, diretto, facile da collegare alle posizioni sorgente (Site) per gli errori e mantiene disaccoppiata l'esecuzione dal frontend.
- **Separazione netta:** l'analisi semantica risolve tutti i nomi (`SymbolId`) e tutti i tipi (`TypeId`) una sola volta prima dell'esecuzione. L'interprete esegue le istruzioni senza dover mai effettuare controlli di tipo o inferenza a runtime.

```

```

# **3\. Sintassi Base**

La sintassi privilegia la chiarezza visiva eliminando la punteggiatura e le keyword non necessarie:

- **Commenti:** solo commenti su singola riga con `//`.
- **Niente punto e virgola (`;`):** gestito tramite _Automatic Semicolon Insertion_ (ASI) nel lexer. Se una riga termina con un identificatore, un letterale, `)`, `]`, `}`, `return`, `break` o `continue`, il newline funge da terminatore di istruzione.
- **Graffa di apertura sulla stessa riga:** la `{` di apertura di `if`, `for` e `def` deve trovarsi sempre sulla stessa riga dell'intestazione (stile Go), evitando che l'ASI inserisca un terminatore prima del blocco.
- **Niente due punti (`:`) e niente frecce (`->`):** i campi di struct, i parametri e il tipo di ritorno delle funzioni seguono sempre una forma lineare (`IDENT TYPE`), e i letterali di struct usano `campo = valore`.
- **Solo `let` per le variabili runtime:** tutte le variabili locali dichiarate con `let` sono liberamente riassegnabili (`x = nuovo_valore`).
- **`def` per le dichiarazioni statiche:** definisce le struct nominali e le funzioni di modulo.
- **Un solo loop (`for`):** stile Go (`for cond { }`, `for { }`, `for x in xs { }`) con `break` e `continue`. Nessuna keyword `while`.
- **Esecuzione top-level:** gli statement scritti a livello radice vengono eseguiti in ordine dall'alto verso il basso senza richiedere una funzione `main()`.

## **Esempio Completo (`build.maki`)**

```
// Configurazione di build
def BuildConfig {
    std String
    flags Vec(String)
    out String
}

def build_cmd(compiler String, cfg BuildConfig, files Vec(String)) String {
    let flag_str = cfg.flags.join(" ")
    let file_str = files.join(" ")
    return compiler + " -std=" + cfg.std + " " + flag_str + " " + file_str + " -o " + cfg.out
}

let compiler = env("CXX") else "clang++"

let cfg = BuildConfig {
    std = "c++20",
    flags = ["-Wall", "-O2"],
    out = "build/app",
}

let sources = fs.glob("src/**/*.cpp")
for src in sources {
    print("Trovato: " + src)
}

let c = build_cmd(compiler, cfg, sources)
cmd(c)
```

---

# **4\. Sistema dei Tipi**

Maki adotta un **sistema dei tipi nominale** con **inferenza locale bottom-up**.

## **Tipi nominali e passaggio per riferimento**

- Confrontare se due tipi coincidono costa O(1) (`idA == idB`).
- Rende chiare ed esplicite strutture di configurazione come `BuildConfig` senza dover confrontare ricorsivamente la forma dei campi.
- **Struct per riferimento:** tutte le struct sono passate e assegnate per riferimento (coerentemente con `Vec(T)`).

## **Regole di inferenza**

- **Su `let`:** il tipo è inferito dal lato destro dell'assegnamento (es. `let n = 42` ha tipo `Int`, `let cfg = BuildConfig { ... }` ha tipo `BuildConfig`). È ammessa l'annotazione esplicita opzionale (`let files Vec(String) = []`).
- **Su funzioni (`def`) e campi di struct:** i tipi sono sempre espliciti. Un'annotazione di ritorno assente indica che la funzione non restituisce un valore.
- **Dichiarazioni statiche:** struct e funzioni sono visibili in tutto il file indipendentemente dall'ordine; le funzioni possono richiamarsi reciprocamente e ricorsivamente. Una funzione non può essere dichiarata due volte e i parametri della stessa funzione devono avere nomi distinti.
- **Namespace e nomi riservati:** tipi e valori hanno namespace distinti; funzioni e variabili top-level condividono il namespace globale dei valori. I nomi dei built-in globali (`print`, `cmd`, `env`, `set_env`, `args`, `exit`, `fs`) sono riservati sia per i tipi sia per le funzioni; i nomi dei tipi built-in (`Int`, `Bool`, `String`, `Vec`) sono riservati ai tipi.

## **Tipi primitivi**

| Tipo     | Descrizione                               |
| :------- | :---------------------------------------- |
| `Int`    | Intero con segno a 64 bit (`int64` in Go) |
| `Bool`   | Booleano (`true` / `false`)               |
| `String` | Stringa UTF-8 immutabile (`string` in Go) |

## **Array dinamici nativi: `Vec(T)`**

Maki dispone di un unico tipo sequenziale dinamico e allocato su heap, `Vec(T)`, mappato direttamente su slice Go.

- **Letterale non vuoto:**`let flags = ["-Wall", "-O2"]` inferisce automaticamente `Vec(String)` dal primo elemento e verifica che tutti gli elementi successivi abbiano lo stesso `TypeId`.
- **Vettore vuoto:** poiché l'inferenza è bottom-up, `[]` da solo non specifica il tipo. Si usa unicamente la forma annotata `let empty Vec(String) = []`.

---

# **5\. Gestione degli Errori: Fail-Fast \+ `else`**

Per mantenere il type system lineare e rendere immediata la scrittura degli script, Maki non utilizza tipi union né eccezioni da catturare con blocchi annidati.

- **Fail-fast di default:** le operazioni di I/O e di sistema (`cmd`, `env`, `fs.read`, `fs.write`, ecc.) restituiscono direttamente il loro tipo di valore (es. `String` o `Bool`). Se l'operazione fallisce o un comando esterno termina con exit code diverso da zero, lo script si ferma immediatamente stampando un messaggio d'errore chiaro su `stderr` ed esce con codice non-zero.
- **Fallback esplicito con `else`:** quando si vuole gestire un valore mancante o un fallimento senza interrompere lo script, si usa `else` per fornire un valore di default dello stesso tipo.

```
let compiler = env("CXX") else "clang++"
let extra_flags = fs.read("local.flags") else ""
```

## Sotto il cofano, le funzioni built-in in Go restituiscono `(Value, error)`: l'interprete propaga automaticamente l'errore fermando l'esecuzione, a meno che l'espressione non sia avvolta da un `else` che cattura il fallimento e valuta l'espressione di fallback.

# **6\. Libreria Built-in**

Due aree essenziali per coprire scripting di sistema, automazione e build C++ (modulo `sys` rimosso a favore di built-in globali):

## **Built-in globali**

- `print(msg String)` — stampa una riga su stdout.
- `cmd(command String) String` — esegue un comando esterno e restituisce stdout (fail-fast in caso di exit code diverso da 0).
- `env(name String) String` — legge una variabile d'ambiente (fail-fast se assente, usabile con `else`).
- `set_env(name String, value String)` — imposta una variabile d'ambiente per il processo corrente e i comandi eseguiti con `cmd` (fail-fast in caso di errore).
- `args() Vec(String)` — restituisce gli argomenti passati da riga di comando allo script.
- `exit(code Int)` — termina immediatamente l'esecuzione con il codice indicato.

## **Modulo `fs`**

- `fs.read(path String) String` — legge un file come stringa UTF-8 (fail-fast se mancante o illeggibile, usabile con `else`).
- `fs.write(path String, content String) Bool` — scrive o sovrascrive un file.
- `fs.glob(pattern String) Vec(String)` — restituisce i path che soddisfano il pattern glob.
- `fs.exists(path String) Bool` — verifica l'esistenza di un file o directory.

## **Metodi base su `String` e `Vec(T)`**

- `String`: concatenazione (`+`), `split(sep String) Vec(String)`, `contains(sub String) Bool`, `len() Int`.
- `Vec(T)`: `push(item T)`, `len() Int`, `join(sep String) String` (su `Vec(String)`), indicizzazione `v[i]`.

---

# **7\. Grammatica (EBNF LL(1))**

Nota per il parser LL(1): nelle intestazioni di `if` e `for`, i letterali di struct non parentesizzati non sono ammessi (per evitare ambiguità tra `IDENT { ... }` come letterale di struct o apertura di blocco).

```
program       = { top_item } ;
top_item      = struct_decl | fn_decl | stmt ;

(* Dichiarazioni statiche *)
struct_decl   = "def", IDENT, "{", { field_decl }, "}" ;
field_decl    = IDENT, type_expr ;

fn_decl       = "def", IDENT, "(", [ param_list ], ")", [ type_expr ], block ;

param_list    = param, { ",", param }, [ "," ] ;
param         = IDENT, type_expr ;

(* Tipi *)
type_expr     = "Int" | "Bool" | "String"
              | "Vec", "(", type_expr, ")"
              | IDENT ;

(* Statement *)
block         = "{", { stmt }, "}" ;
stmt          = let_stmt
              | return_stmt
              | if_stmt
              | for_stmt
              | "break"
              | "continue"
              | assign_or_expr_stmt ;

let_stmt      = "let", IDENT, [ type_expr ], "=", expr ;
return_stmt   = "return", [ expr ] ;
if_stmt       = "if", expr, block, [ "else", ( if_stmt | block ) ] ;
for_stmt      = "for", [ IDENT, "in", expr | expr ], block ;
assign_or_expr_stmt = postfix, [ "=", expr ] ;

(* Espressioni *)

expr          = logic_or ;
logic_or      = logic_and, { "||", logic_and } ;
logic_and     = equality, { "&&", equality } ;
equality      = comparison, { ( "==" | "!=" ), comparison } ;

comparison    = else_fallback, { ( "<" | ">" | "<=" | ">=" ), else_fallback } ;
else_fallback = term, { "else", term } ;
term          = factor, { ( "+" | "-" ), factor } ;
factor        = unary, { ( "*" | "/" | "%" ), unary } ;
unary         = ( "-" | "!" ), unary | postfix ;
postfix       = primary, { call_suffix | index_suffix | field_suffix } ;


call_suffix   = "(", [ expr, { ",", expr }, [ "," ] ], ")" ;
index_suffix  = "[", expr, "]" ;
field_suffix  = ".", IDENT ;

primary       = INT | STRING | "true" | "false"
              | array_lit
              | struct_lit
              | IDENT
              | "(", expr, ")" ;

array_lit     = "[", [ expr, { ",", expr }, [ "," ] ], "]" ;
struct_lit    = IDENT, "{", [ field_init, { ",", field_init }, [ "," ] ], "}" ;
field_init    = IDENT, "=", expr ;
```

---

# **8\. Post-V1 (Idee Parcheggiate)**

Le seguenti funzionalità sono intenzionalmente escluse dalla V1 per mantenere il linguaggio minimale e veloce da implementare, ma potranno essere aggiunte in seguito:

- Interpolazione di stringhe (es. `"${var}"`).
- `cmd` con lista di argomenti per gestire path con spazi senza escaping manuale.
- Streaming live di `stdout`/`stderr` per comandi lenti.
- Primitive `fs` aggiuntive (`mkdir`, `rm`, manipolazione path/estensioni).
- Helper di errore personalizzati (es. `fail("messaggio")`).
