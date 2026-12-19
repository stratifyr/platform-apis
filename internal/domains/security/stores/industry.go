package stores

import "gofr.dev/pkg/gofr/http"

const (
	AutomobileAndAutoComponents Industry = iota
	CapitalGoods
	Chemicals
	Construction
	ConstructionMaterials
	ConsumerDurables
	ConsumerServices
	Diversified
	FastMovingConsumerGoods
	FinancialServices
	ForestMaterials
	Healthcare
	InformationTechnology
	MediaEntertainmentAndPublication
	MetalsAndMining
	OilGasAndConsumableFuels
	Power
	Realty
	Services
	Telecommunication
	Textiles
	MarketIndex
	Bond
	Gold
	Silver
	Utilities
	Metals
	ElectronicTechnology
)

type Industry int

var industryNames = map[Industry]string{ //nolint:gochecknoglobals // static display-name lookup
	AutomobileAndAutoComponents:      "Automobile and Auto Components",
	CapitalGoods:                     "Capital Goods",
	Chemicals:                        "Chemicals",
	Construction:                     "Construction",
	ConstructionMaterials:            "Construction Materials",
	ConsumerDurables:                 "Consumer Durables",
	ConsumerServices:                 "Consumer Services",
	Diversified:                      "Diversified",
	FastMovingConsumerGoods:          "Fast Moving Consumer Goods",
	FinancialServices:                "Financial Services",
	ForestMaterials:                  "Forest Materials",
	Healthcare:                       "Healthcare",
	InformationTechnology:            "Information Technology",
	MediaEntertainmentAndPublication: "Media Entertainment & Publication",
	MetalsAndMining:                  "Metals & Mining",
	OilGasAndConsumableFuels:         "Oil Gas & Consumable Fuels",
	Power:                            "Power",
	Realty:                           "Realty",
	Services:                         "Services",
	Telecommunication:                "Telecommunication",
	Textiles:                         "Textiles",
	MarketIndex:                      "Index",
	Bond:                             "Bond",
	Gold:                             "Gold",
	Silver:                           "Silver",
	Utilities:                        "Utilities",
	Metals:                           "Metals",
	ElectronicTechnology:             "Electronic Technology",
}

func (ex Industry) String() string {
	return industryNames[ex]
}

var industryValues = map[string]Industry{ //nolint:gochecknoglobals // static reverse lookup
	"Automobile and Auto Components":    AutomobileAndAutoComponents,
	"Capital Goods":                     CapitalGoods,
	"Chemicals":                         Chemicals,
	"Construction":                      Construction,
	"Construction Materials":            ConstructionMaterials,
	"Consumer Durables":                 ConsumerDurables,
	"Consumer Services":                 ConsumerServices,
	"Diversified":                       Diversified,
	"Fast Moving Consumer Goods":        FastMovingConsumerGoods,
	"Financial Services":                FinancialServices,
	"Forest Materials":                  ForestMaterials,
	"Healthcare":                        Healthcare,
	"Information Technology":            InformationTechnology,
	"Media Entertainment & Publication": MediaEntertainmentAndPublication,
	"Metals & Mining":                   MetalsAndMining,
	"Oil Gas & Consumable Fuels":        OilGasAndConsumableFuels,
	"Power":                             Power,
	"Realty":                            Realty,
	"Services":                          Services,
	"Telecommunication":                 Telecommunication,
	"Textiles":                          Textiles,
	"Index":                             MarketIndex,
	"Bond":                              Bond,
	"Gold":                              Gold,
	"Silver":                            Silver,
	"Utilities":                         Utilities,
	"Metals":                            Metals,
	"Electronic Technology":             ElectronicTechnology,
}

func IndustryFromString(str string) (Industry, error) {
	industry, ok := industryValues[str]
	if !ok {
		return 0, http.ErrorEntityNotFound{Name: "industries", Value: str}
	}

	return industry, nil
}
