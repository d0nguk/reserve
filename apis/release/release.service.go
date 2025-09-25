package release

type ReleaseService struct {
}

var releaseServiceInstance *ReleaseService = nil

func ReleaseServiceInstance() *ReleaseService {
	if releaseServiceInstance == nil {
		releaseServiceInstance = &ReleaseService{}
	}

	return releaseServiceInstance
}

func (con *ReleaseService) GetLatestRelease() (bool, error) {
	return false, nil
}
