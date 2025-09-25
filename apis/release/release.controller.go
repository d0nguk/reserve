package release

import (
	"net/http"
	"reserve_backend/common/utils"

	"github.com/gin-gonic/gin"
)

type ReleaseController struct {
	releaseService *ReleaseService
}

var releaseControllerInstance *ReleaseController = nil

func ReleaseControllerInstance() *ReleaseController {
	if releaseControllerInstance == nil {
		releaseControllerInstance = &ReleaseController{
			releaseService: ReleaseServiceInstance(),
		}
	}

	return releaseControllerInstance
}

func (con *ReleaseController) GetLatestRelease() gin.HandlerFunc {
	return func(c *gin.Context) {
		res, err := con.releaseService.GetLatestRelease()
		if err != nil {
			utils.FailureResponse(c, http.StatusServiceUnavailable, err.Error(), nil)
			return
		}

		utils.SuccessResponse(c, http.StatusOK, "success", res)
	}
}
