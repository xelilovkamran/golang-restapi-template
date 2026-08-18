package invokers

func Invokers() []interface{} {
	return []interface{}{
		RegisterRoutes,
		StartServer,
	}
}
