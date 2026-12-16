package parser

import "github.com/willie68/gocomal/internal/tokenizer"

// Stmt ist eine Anweisung. nil bedeutet eine leere Zeile.
type Stmt interface{ stmt() }

// Expr ist ein Ausdruck.
type Expr interface{ expr() }

type PrintStmt struct {
	File  Expr
	Rec   Expr
	Using Expr
	Exprs []Expr
	Tabs  []bool
	Seps  []tokenizer.Kind
	Trail bool
}

type ZoneStmt struct {
	Width Expr
}

// LValue ist das Ziel einer Zuweisung, eines READ oder eines INPUT.
type LValue struct {
	Name  string
	Index []Expr
	Sub   *Substr
}

// Substr ist eine Teilzeichenkette name$(start:ende). Start oder Ende können fehlen.
type Substr struct {
	Start Expr
	End   Expr
}

// AssignStmt weist zu. Op ist := (auch für =), :+ oder :-.
type AssignStmt struct {
	Target LValue
	Expr   Expr
	Op     tokenizer.Kind
}

type CallStmt struct {
	Name string
	Args []Expr
}

// Param ist ein PROC- oder FUNC-Parameter. Array meint name().
type Param struct {
	Name     string
	Ref      bool
	Array    bool
	NamePass bool
	Proc     bool
	Func     bool
}

type ProcStmt struct {
	Name    string
	Params  []Param
	IsFunc  bool
	Closed  bool
	Listed  bool
	Static  bool
	Dynamic bool
	File    Expr
	After   int
	End     int
}

type ImportItem struct {
	Name  string
	Array bool
}

type ImportStmt struct {
	From  string
	Items []ImportItem
}

type LocalStmt struct {
	Items []DimItem
}

// SelectStmt lenkt PRINT oder INPUT auf eine Datei. Ein leerer Name stellt Konsole oder Tastatur wieder her.
type SelectStmt struct {
	Input bool
	File  Expr
}

// DirStmt listet Verzeichnisnamen. Pattern nil listet das Arbeitsverzeichnis.
type DirStmt struct {
	Pattern Expr
}

// DeleteStmt löscht eine Datei.
type DeleteStmt struct {
	Name Expr
}

// OsStmt gibt den Befehl an das Betriebssystem weiter. PASS ist dasselbe.
type OsStmt struct {
	Cmd Expr
}

// PathStmt ist CHDIR, MKDIR oder RMDIR.
type PathStmt struct {
	Op   tokenizer.Kind
	Path Expr
}

// UnitStmt setzt das Laufwerk.
type UnitStmt struct {
	Name Expr
}

type EndProcStmt struct {
	Name   string
	IsFunc bool
}

type ReturnStmt struct {
	Expr Expr
}

type DimBound struct {
	Low  Expr
	High Expr
}

type DimItem struct {
	Name   string
	Bounds []DimBound
	StrLen Expr
}

type DimStmt struct {
	Items []DimItem
}

type InputStmt struct {
	File   Expr
	Rec    Expr
	Prompt Expr
	Vars   []LValue
}

type DataStmt struct {
	Exprs []Expr
}

type ReadStmt struct {
	Vars []LValue
}

// OpenMode ist die Zugriffsart von OPEN FILE.
type OpenMode int

const (
	OpenRead OpenMode = iota
	OpenWrite
	OpenAppend
	OpenRandom
)

type OpenStmt struct {
	File      Expr
	Name      Expr
	Mode      OpenMode
	RecLen    Expr
	ReadOnly  bool
	WriteOnly bool
}

type CloseStmt struct {
	Files []Expr
}

type ReadFileStmt struct {
	File Expr
	Rec  Expr
	Vars []LValue
}

type WriteStmt struct {
	File Expr
	Rec  Expr
	Vars []LValue
}

type RestoreStmt struct {
	Label string
	Pos   int
}

type GotoStmt struct {
	Name   string
	Target int
}

type LabelStmt struct {
	Name string
}

type IfStmt struct {
	Cond  Expr
	Body  Stmt
	Next  int
	After int
}

type ElifStmt struct {
	Cond  Expr
	Next  int
	After int
}

type ElseStmt struct {
	After int
}

type EndIfStmt struct{}

type CaseStmt struct {
	Expr  Expr
	Next  int
	After int
}

type WhenStmt struct {
	Op    tokenizer.Kind
	Exprs []Expr
	Next  int
	After int
}

type OtherwiseStmt struct {
	After int
}

type EndCaseStmt struct{}

type TrapStmt struct {
	Handler int
	After   int
}

// TrapEscStmt schaltet den Abbruch per Taste ein oder aus.
type TrapEscStmt struct {
	On bool
}

// TraceStmt schaltet die Zeilenverfolgung ein oder aus.
type TraceStmt struct {
	On bool
}

// PageStmt löscht den Bildschirm.
type PageStmt struct{}

// CursorStmt setzt die Schreibmarke. Col ist die Spalte, Row die Zeile, beide ab 0.
type CursorStmt struct {
	Col Expr
	Row Expr
}

type HandlerStmt struct {
	After int
}

type EndTrapStmt struct{}

type RetryStmt struct{}

type ForStmt struct {
	Target  LValue
	From    Expr
	To      Expr
	Step    Expr
	HasStep bool
	DownTo  bool
	Body    Stmt
	After   int
}

type EndForStmt struct {
	Target LValue
}

type WhileStmt struct {
	Cond  Expr
	Body  Stmt
	After int
}

type EndWhileStmt struct {
	Head int
}

type RepeatStmt struct{}

type LoopStmt struct {
	After int
}

type EndLoopStmt struct {
	Head int
}

// ExitStmt verlässt die nächste LOOP. When fehlt bei einem bloßen EXIT.
type ExitStmt struct {
	When Expr
	Loop int
}

type NullStmt struct{}

type UntilStmt struct {
	Cond  Expr
	Head  int
	After int
}

type StopStmt struct {
	Expr Expr
}

type RunStmt struct {
	File Expr
}

type EndStmt struct{}

// SeqStmt sind mehrere Anweisungen einer Zeile, getrennt durch ";".
type SeqStmt struct {
	Stmts []Stmt
}

type NumberExpr struct {
	Int     int64
	Float   float64
	IsFloat bool
}

type StringExpr struct {
	Value string
}

type VarExpr struct {
	Name string
}

type ApplyExpr struct {
	Name string
	Args []Expr
}

type SubstrExpr struct {
	Base  Expr
	Start Expr
	End   Expr
}

type EodExpr struct{}

type BuiltinExpr struct {
	Op   tokenizer.Kind
	Args []Expr
}

type UnaryExpr struct {
	Op   tokenizer.Kind
	Expr Expr
}

type BinaryExpr struct {
	Op    tokenizer.Kind
	Left  Expr
	Right Expr
}

func (*PrintStmt) stmt()     {}
func (*ZoneStmt) stmt()      {}
func (*AssignStmt) stmt()    {}
func (*IfStmt) stmt()        {}
func (*ElifStmt) stmt()      {}
func (*ElseStmt) stmt()      {}
func (*EndIfStmt) stmt()     {}
func (*CaseStmt) stmt()      {}
func (*WhenStmt) stmt()      {}
func (*OtherwiseStmt) stmt() {}
func (*EndCaseStmt) stmt()   {}
func (*TrapStmt) stmt()      {}
func (*TrapEscStmt) stmt()   {}
func (*TraceStmt) stmt()     {}
func (*PageStmt) stmt()      {}
func (*CursorStmt) stmt()    {}
func (*HandlerStmt) stmt()   {}
func (*EndTrapStmt) stmt()   {}
func (*RetryStmt) stmt()     {}
func (*ForStmt) stmt()       {}
func (*EndForStmt) stmt()    {}
func (*WhileStmt) stmt()     {}
func (*EndWhileStmt) stmt()  {}
func (*RepeatStmt) stmt()    {}
func (*LoopStmt) stmt()      {}
func (*EndLoopStmt) stmt()   {}
func (*ExitStmt) stmt()      {}
func (*NullStmt) stmt()      {}
func (*UntilStmt) stmt()     {}
func (*StopStmt) stmt()      {}
func (*RunStmt) stmt()       {}
func (*EndStmt) stmt()       {}
func (*CallStmt) stmt()      {}
func (*ProcStmt) stmt()      {}
func (*ImportStmt) stmt()    {}
func (*LocalStmt) stmt()     {}
func (*SelectStmt) stmt()    {}
func (*DirStmt) stmt()       {}
func (*DeleteStmt) stmt()    {}
func (*OsStmt) stmt()        {}
func (*PathStmt) stmt()      {}
func (*UnitStmt) stmt()      {}
func (*EndProcStmt) stmt()   {}
func (*ReturnStmt) stmt()    {}
func (*DimStmt) stmt()       {}
func (*InputStmt) stmt()     {}
func (*DataStmt) stmt()      {}
func (*ReadStmt) stmt()      {}
func (*OpenStmt) stmt()      {}
func (*CloseStmt) stmt()     {}
func (*ReadFileStmt) stmt()  {}
func (*WriteStmt) stmt()     {}
func (*RestoreStmt) stmt()   {}
func (*GotoStmt) stmt()      {}
func (*LabelStmt) stmt()     {}
func (*SeqStmt) stmt()       {}

func (*NumberExpr) expr()  {}
func (*StringExpr) expr()  {}
func (*VarExpr) expr()     {}
func (*UnaryExpr) expr()   {}
func (*BinaryExpr) expr()  {}
func (*ApplyExpr) expr()   {}
func (*SubstrExpr) expr()  {}
func (*EodExpr) expr()     {}
func (*BuiltinExpr) expr() {}
