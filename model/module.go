package model

type Module struct {
	ID   int
	Name string
}

const (
	ModuleCreateOrder   = 1
	ModuleOrderProgress = 2
	ModuleDashboardA    = 3
	ModuleDashboardB    = 4
)

var AvailableModules = []Module{
	{ID: ModuleCreateOrder, Name: "Create Order"},
	{ID: ModuleOrderProgress, Name: "Order Progress"},
	{ID: ModuleDashboardA, Name: "Dashboard A"},
	{ID: ModuleDashboardB, Name: "Dashboard B"},
}
