package zoem

// TypePrefix relaciona el tipo de requisito con el prefijo de su ID.
var TypePrefix = map[string]string{"Funcional": "FUN", "No Funcional": "NFR", "Interfaz": "INT"}

// DefaultCatalogs devuelve los valores permitidos de serie, copiados
// literalmente de las plantillas ISO 29148 / 29119-3.
func DefaultCatalogs() map[string][]string {
	return map[string][]string{
		"tipo_req":         {"Funcional", "No Funcional", "Interfaz"},
		"estado_req":       {"Borrador", "En revisión", "Aprobado", "Implementado", "Verificado"},
		"prioridad_req":    {"Must Have", "Should Have", "Could Have", "Won't Have"},
		"riesgo":           {"Alto", "Medio", "Bajo"},
		"estabilidad":      {"Alta", "Media", "Baja"},
		"verificacion":     {"Prueba", "Inspección", "Análisis", "Demostración"},
		"nivel":            {"Unitaria", "Integración", "Sistema", "Aceptación"},
		"tipo_tc":          {"Funcional", "Seguridad", "Rendimiento", "Usabilidad", "Regresión"},
		"prioridad_tc":     {"Alta", "Media", "Baja"},
		"estado_ejecucion": {"Pendiente", "En Ejecución", "Aprobado / Pass", "Fallido / Fail", "Bloqueado"},
		"severidad":        {"Crítica", "Alta", "Media", "Baja"},
		"prioridad_bug":    {"Alta", "Media", "Baja"},
		"estado_hu":        {"Borrador", "En revisión", "Aprobada", "Implementada", "Verificada"},
		"estado_bug":       {"Abierto", "En Corrección", "Listo para Retest", "Cerrado"},
	}
}
