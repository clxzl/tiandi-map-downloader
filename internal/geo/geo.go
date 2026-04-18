// Package geo 提供地理数据处理工具（GeoJSON 加载等）
package geo

import (
	"os"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	log "github.com/sirupsen/logrus"
)

// LoadCollection 从 GeoJSON 文件加载几何集合
func LoadCollection(path string) orb.Collection {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("unable to read file %s: %v", path, err)
	}

	fc, err := geojson.UnmarshalFeatureCollection(data)
	if err != nil {
		log.Fatalf("unable to unmarshal feature collection from %s: %v", path, err)
	}

	collection := make(orb.Collection, 0, len(fc.Features))
	for _, f := range fc.Features {
		collection = append(collection, f.Geometry)
	}
	return collection
}
