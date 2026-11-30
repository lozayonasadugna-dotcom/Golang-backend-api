package order

import "log/slog"

type Phone string

func (p Phone) LogValue() slog.Value {
	value := string(p)
	if len(value) < 4 {
		return slog.StringValue("******")
	}
	return slog.StringValue("******" + value[len(value)-2:])
}
