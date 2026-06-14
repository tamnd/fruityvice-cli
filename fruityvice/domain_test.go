package fruityvice

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring, which need no network. The client's HTTP behaviour is
// covered in fruityvice_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "fruityvice" {
		t.Errorf("Scheme = %q, want fruityvice", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "fruityvice" {
		t.Errorf("Identity.Binary = %q, want fruityvice", info.Identity.Binary)
	}
}

func TestClassifyWordLike(t *testing.T) {
	typ, id, err := Domain{}.Classify("apple")
	if err != nil {
		t.Fatal(err)
	}
	if typ != "fruit" {
		t.Errorf("Classify(apple) type = %q, want fruit", typ)
	}
	if id != "apple" {
		t.Errorf("Classify(apple) id = %q, want apple", id)
	}
}

func TestClassifyURL(t *testing.T) {
	typ, id, err := Domain{}.Classify("https://fruityvice.com/api/fruit/banana")
	if err != nil {
		t.Fatal(err)
	}
	if typ != "fruit" {
		t.Errorf("Classify(url) type = %q, want fruit", typ)
	}
	if id != "banana" {
		t.Errorf("Classify(url) id = %q, want banana", id)
	}
}

func TestClassifyEmpty(t *testing.T) {
	_, _, err := Domain{}.Classify("")
	if err == nil {
		t.Error("Classify empty string should return error")
	}
}

func TestLocateFruit(t *testing.T) {
	got, err := Domain{}.Locate("fruit", "apple")
	want := "https://" + Host + "/api/fruit/apple"
	if err != nil || got != want {
		t.Errorf("Locate(fruit,apple) = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestLocateUnknownType(t *testing.T) {
	_, err := Domain{}.Locate("unknown", "x")
	if err == nil {
		t.Error("Locate with unknown type should return error")
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.ResolveOn("fruityvice", "apple")
	if err != nil || got.String() != "fruityvice://fruit/apple" {
		t.Errorf("ResolveOn = (%q, %v), want fruityvice://fruit/apple", got.String(), err)
	}
}
