package listing

import (
	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func repoUpdate(p entity.Profile) repo.UpdateProfileParams {
	return repo.UpdateProfileParams{ID: p.ID, Role: p.Role, Phone: p.Phone, CarModel: p.CarModel, CarBrand: p.CarBrand, Amenities: p.Amenities, Gender: p.Gender}
}
