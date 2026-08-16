package slugcase

import "testing"

func TestConversions(t *testing.T) {
	cases := []struct {
		in, camel, pascal, snake, kebab string
	}{
		{"foo_bar", "fooBar", "FooBar", "foo_bar", "foo-bar"},
		{"HTTPServer", "httpServer", "HTTPServer", "http_server", "http-server"},
		{"fooBarBaz", "fooBarBaz", "FooBarBaz", "foo_bar_baz", "foo-bar-baz"},
		{"userID", "userID", "UserID", "user_id", "user-id"},
		{"Foo Bar!", "fooBar", "FooBar", "foo_bar", "foo-bar"},
		{"already_snake_1", "alreadySnake1", "AlreadySnake1", "already_snake_1", "already-snake-1"},
	}
	for _, c := range cases {
		if got := Camel(c.in); got != c.camel {
			t.Errorf("Camel(%q)=%q want %q", c.in, got, c.camel)
		}
		if got := Pascal(c.in); got != c.pascal {
			t.Errorf("Pascal(%q)=%q want %q", c.in, got, c.pascal)
		}
		if got := Snake(c.in); got != c.snake {
			t.Errorf("Snake(%q)=%q want %q", c.in, got, c.snake)
		}
		if got := Kebab(c.in); got != c.kebab {
			t.Errorf("Kebab(%q)=%q want %q", c.in, got, c.kebab)
		}
	}
}
