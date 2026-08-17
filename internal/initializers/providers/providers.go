package providers

func Dependencies() []interface{} {
	return []interface{}{
		// Configuration
		NewConfig,
		NewLogger,

		// Server
		NewRouter,
		NewServer,
	}
}
