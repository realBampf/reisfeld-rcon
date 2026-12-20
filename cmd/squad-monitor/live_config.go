package main

import "github.com/Sledro/hllrcon/internal/monitorconfig"

type SquadLiveConfig = monitorconfig.Config

func squadConfigPath() string                       { return monitorconfig.Path("squadlead") }
func loadSquadLiveConfig() (SquadLiveConfig, error) { return monitorconfig.Load("squadlead") }
