package inventory

type Repository interface {
    FindAll() ([]Material, error)
}

type MemoryRepository struct{}

func (MemoryRepository) FindAll() ([]Material, error) {
    return []Material{
        {Code: "L50", Name: "Siku 50x50x5", Stock: 120},
        {Code: "PL8", Name: "Plat 8 mm", Stock: 40},
    }, nil
}
