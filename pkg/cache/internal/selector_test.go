package internal_test

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/cache/internal"
)

func TestSelectorApplyToList(t *testing.T) {
	shardExpr := "shardRange(object.metadata.uid, '0x0', '0x8000000000000000')"
	
	selector := internal.Selector{
		Label: labels.SelectorFromSet(map[string]string{"app": "test"}),
		Field: fields.SelectorFromSet(map[string]string{"metadata.name": "foo"}),
		Shard: shardExpr,
	}
	
	opts := &metav1.ListOptions{}
	selector.ApplyToList(opts)
	
	if opts.LabelSelector != "app=test" {
		t.Errorf("Expected LabelSelector to be 'app=test', got %q", opts.LabelSelector)
	}
	
	if opts.FieldSelector != "metadata.name=foo" {
		t.Errorf("Expected FieldSelector to be 'metadata.name=foo', got %q", opts.FieldSelector)
	}
	
	if opts.ShardSelector != shardExpr {
		t.Errorf("Expected ShardSelector to be %q, got %q", shardExpr, opts.ShardSelector)
	}
}

func TestSelectorApplyToListEmptyShard(t *testing.T) {
	selector := internal.Selector{
		Label: labels.SelectorFromSet(map[string]string{"app": "test"}),
		Field: fields.SelectorFromSet(map[string]string{"metadata.name": "foo"}),
		Shard: "",
	}
	
	opts := &metav1.ListOptions{}
	selector.ApplyToList(opts)
	
	if opts.ShardSelector != "" {
		t.Errorf("Expected ShardSelector to be empty, got %q", opts.ShardSelector)
	}
}
