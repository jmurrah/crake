package initproject

// Stages lists the work selected for this project, in execution order.
func (s *State) Stages() []Stage {
	var stages []Stage
	if !s.Started() {
		stages = append(stages, AppStage)
	}
	if s.Organization != "" {
		if s.DatabaseRef == "" {
			stages = append(stages, DatabaseStage)
		}
		stages = append(stages, DatabaseConfigStage)
	}
	if s.Team != "" {
		stages = append(stages, HostingStage)
		if s.DeployNow {
			stages = append(stages, DeploymentStage)
		}
	}
	return stages
}

func (s Setup) stage(stage Stage, work func() error) error {
	if s.Stage == nil {
		return work()
	}
	return s.Stage(stage, work)
}
