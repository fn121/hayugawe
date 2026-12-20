package application

import (
	"github.com/fn121/hayugawe/internal/auth/application/commands"
	"github.com/fn121/hayugawe/internal/auth/application/queries"
)

type Application struct {
	Commands Commands
	Queries Queries
}

type Commands struct {
	Login commands.LoginHandler
	Register commands.RegisterHandler
}

type Queries struct {
	Profile queries.ProfileQueryHandler
}