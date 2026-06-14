---
title: "Add a command"
description: "Model a new fruit operation and expose it as a command, a route, and a tool at once."
weight: 10
---

fruityvice ships five operations: `all`, `fruit`, `family`, `genus`, and `order`.
If the Fruityvice API grows new endpoints, adding a command takes two files.

## 1. Add a client method

In `fruityvice/fruityvice.go`, add a method that calls the new endpoint and
returns a typed record:

```go
func (c *Client) ByNutrition(ctx context.Context, field string, min, max float64) ([]Fruit, error) {
    rawURL := fmt.Sprintf("%s/api/fruit/nutrition?nutrition=%s&min=%g&max=%g",
        c.cfg.BaseURL, field, min, max)
    b, err := c.get(ctx, rawURL)
    if err != nil {
        return nil, err
    }
    var wires []wireFruit
    if err := json.Unmarshal(b, &wires); err != nil {
        return nil, fmt.Errorf("decode nutrition results: %w", err)
    }
    fruits := make([]Fruit, len(wires))
    for i, w := range wires {
        fruits[i] = w.toFruit()
    }
    return fruits, nil
}
```

## 2. Declare the operation

In `fruityvice/domain.go`, add an input struct and a handler, then register it
in `Register`:

```go
type nutritionInput struct {
    Field  string  `kit:"arg" help:"nutrition field (calories, fat, sugar...)"`
    Min    float64 `kit:"flag" help:"minimum value"`
    Max    float64 `kit:"flag" help:"maximum value"`
    Client *Client `kit:"inject"`
}

func nutritionOp(ctx context.Context, in nutritionInput, emit func(*Fruit) error) error {
    fruits, err := in.Client.ByNutrition(ctx, in.Field, in.Min, in.Max)
    if err != nil {
        return err
    }
    for i := range fruits {
        if err := emit(&fruits[i]); err != nil {
            return err
        }
    }
    return nil
}

// inside Register(app):
kit.Handle(app, kit.OpMeta{Name: "nutrition", Group: "read", List: true,
    Summary: "Filter fruits by nutritional value",
    Args: []kit.Arg{{Name: "field", Help: "nutrition field"}}}, nutritionOp)
```

That is the whole change. The operation immediately becomes:

```bash
fruityvice nutrition calories --min 50 --max 100
curl 'localhost:7777/v1/nutrition/calories?min=50&max=100'
```

## Resolver ops and list ops

Two flags shape how a host treats an operation:

- **`Single: true`** with **`Resolver: true`** marks the canonical one-record
  fetch for a `URIType`. It answers `ant get`. The `fruit` command is this kind.
- **`List: true`** marks a multi-record lister. It answers `ant ls`.
  `all`, `family`, `genus`, and `order` are all list ops.

See [output formats](/reference/output/) for how records render, and
[resource URIs](/guides/resource-uris/) for how a host addresses them.
