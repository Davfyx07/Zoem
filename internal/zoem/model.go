// Package zoem implementa el modelo y las reglas de Zoem: requisitos,
// casos de prueba, defectos y resultados guardados como YAML bajo zoem/.
package zoem

// Rutas relativas a la raíz del proyecto.
const (
	Dir         = "zoem"
	ReqDir      = "zoem/requisitos"
	TestDir     = "zoem/pruebas"
	DefectDir   = "zoem/defectos"
	StoryDir    = "zoem/historias"
	ResultsFile = "zoem/resultados.yaml"
	LockFile    = "zoem/zoem.lock"
	ConfigFile  = "zoem/config.yaml"
)

// Requirement es un requisito con las 20 columnas de la matriz ISO 29148.
type Requirement struct {
	File           string   `yaml:"-"`
	Body           string   `yaml:"-"`
	ID             string   `yaml:"id"`
	Type           string   `yaml:"tipo"`
	Title          string   `yaml:"titulo"`
	Version        string   `yaml:"version"`
	Date           string   `yaml:"fecha"`
	Status         string   `yaml:"estado"`
	Source         string   `yaml:"fuente"`
	Need           string   `yaml:"necesidad"`
	Statement      string   `yaml:"declaracion"`
	Actors         []string `yaml:"actores"`
	Preconditions  string   `yaml:"precondiciones"`
	Postconditions string   `yaml:"postcondiciones"`
	Priority       string   `yaml:"prioridad"`
	Risk           string   `yaml:"riesgo"`
	Stability      string   `yaml:"estabilidad"`
	Effort         float64  `yaml:"esfuerzo"`
	Origin         []string `yaml:"origen"`
	DependsOn      []string `yaml:"depende_de"`
	Verification   string   `yaml:"verificacion"`
	Quality        []string `yaml:"calidad"`
	Notes          string   `yaml:"observaciones"`
}

// TestCase es la especificación de un caso de prueba (ISO 29119-3).
// Los datos de ejecución viven aparte, en Result.
type TestCase struct {
	File          string   `yaml:"-"`
	Body          string   `yaml:"-"`
	ID            string   `yaml:"id"`
	Requirement   string   `yaml:"requisito"`
	Story         string   `yaml:"historia"`
	Scenario      string   `yaml:"escenario"`
	Module        string   `yaml:"modulo"`
	Title         string   `yaml:"titulo"`
	Objective     string   `yaml:"objetivo"`
	Level         string   `yaml:"nivel"`
	Type          string   `yaml:"tipo"`
	Priority      string   `yaml:"prioridad"`
	Preconditions string   `yaml:"precondiciones"`
	Data          string   `yaml:"datos"`
	Steps         []string `yaml:"pasos"`
	Expected      string   `yaml:"esperado"`
	Automated     bool     `yaml:"automatizada"`
	TestFile      string   `yaml:"archivo"`
}

// Story es una historia de usuario: Connextra (como/quiero/para) y
// escenarios Gherkin, que son los criterios de aceptación.
type Story struct {
	File         string   `yaml:"-"`
	Body         string   `yaml:"-"`
	ID           string   `yaml:"id"`
	Title        string   `yaml:"titulo"`
	As           string   `yaml:"como"`
	Want         string   `yaml:"quiero"`
	SoThat       string   `yaml:"para"`
	Requirements []string `yaml:"requisitos"`
	Estimate     float64  `yaml:"estimacion"`
	Priority     string   `yaml:"prioridad"`
	Status       string   `yaml:"estado"`
	DependsOn    []string `yaml:"depende_de"`
	Scenarios    string   `yaml:"escenarios"`
}

// Defect es un registro del log de defectos.
type Defect struct {
	File     string `yaml:"-"`
	Body     string `yaml:"-"`
	ID       string `yaml:"id"`
	Case     string `yaml:"caso"`
	Summary  string `yaml:"resumen"`
	Steps    string `yaml:"pasos"`
	Severity string `yaml:"severidad"`
	Priority string `yaml:"prioridad"`
	Status   string `yaml:"estado"`
	Owner    string `yaml:"responsable"`
}

// Result es la ejecución registrada de un caso de prueba.
type Result struct {
	Status   string `yaml:"estado"`
	Actual   string `yaml:"obtenido"`
	Owner    string `yaml:"responsable"`
	Date     string `yaml:"fecha"`
	Source   string `yaml:"fuente"`
	Evidence string `yaml:"evidencias"`
}

// Config es el contenido de zoem/config.yaml.
type Config struct {
	Tests    TestsConfig         `yaml:"pruebas"`
	Stories  StoriesConfig       `yaml:"historias"`
	Catalogs map[string][]string `yaml:"catalogos"`
}

// TestsConfig indica cómo ejecutar los tests y dónde dejan su JUnit.
type TestsConfig struct {
	Command string `yaml:"comando"`
	JUnit   string `yaml:"junit"`
}

// StoriesConfig ajusta las reglas INVEST; MaxEstimate 0 = 8 (por defecto).
type StoriesConfig struct {
	MaxEstimate float64 `yaml:"max_estimacion"`
}

// Severity distingue errores (bloquean) de avisos.
type Severity int

// Severidades de un Finding.
const (
	Error Severity = iota
	Warning
)

// Finding es un hallazgo de validación sobre el artefacto ID.
type Finding struct {
	Severity Severity
	ID       string
	Msg      string
}

// Project es todo lo cargado desde zoem/ en la raíz Root.
type Project struct {
	Root       string
	Reqs       []Requirement
	Stories    []Story
	Tests      []TestCase
	Defects    []Defect
	Results    map[string]Result
	Config     Config
	Catalogs   map[string][]string
	LoadErrors []Finding
}
