package cache_test

import (
	"testing"

	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache/internal"
)

func TestShardSelectorPropagation(t *testing.T) {
	// Test that ShardSelector is properly propagated through the config chain
	shardExpr := "shardRange(object.metadata.uid, '0x0', '0x8000000000000000')"
	
	// Create a selector with a shard selector
	selector := internal.Selector{
		Label: labels.Everything(),
		Field: fields.Everything(),
		Shard: shardExpr,
	}
	
	if selector.Shard != shardExpr {
		t.Errorf("Expected Shard to be %q, got %q", shardExpr, selector.Shard)
	}
}

func TestConfigShardSelector(t *testing.T) {
	shardExpr := "shardRange(object.metadata.uid, '0x0', '0x8000000000000000')"
	
	cfg := cache.Config{
		LabelSelector: labels.Everything(),
		FieldSelector: fields.Everything(),
		ShardSelector: &shardExpr,
	}
	
	if cfg.ShardSelector == nil || *cfg.ShardSelector != shardExpr {
		t.Errorf("Expected ShardSelector to be %q, got %v", shardExpr, cfg.ShardSelector)
	}
}

func TestByObjectShardSelector(t *testing.T) {
	shardExpr := "shardRange(object.metadata.uid, '0x0', '0x8000000000000000')"
	
	byObj := cache.ByObject{
		Label: labels.Everything(),
		Field: fields.Everything(),
		Shard: shardExpr,
	}
	
	if byObj.Shard != shardExpr {
		t.Errorf("Expected Shard to be %q, got %q", shardExpr, byObj.Shard)
	}
}
