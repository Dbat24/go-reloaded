package processor

import "testing"

func TestHexConversion(t *testing.T) {
	cases := []struct{ in, want string }{
		{"1E (hex) files were added", "30 files were added"},
		{"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", "Simply add 66 and 2 and you will see the result is 68."},
	}
	for _, c := range cases {
		got := Process(c.in)
		if got != c.want {
			t.Errorf("Process(%q)\n  got  %q\n  want %q", c.in, got, c.want)
		}
	}
}

func TestBinConversion(t *testing.T) {
	got := Process("It has been 10 (bin) years")
	want := "It has been 2 years"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUpModifier(t *testing.T) {
	got := Process("Ready, set, go (up) !")
	want := "Ready, set, GO!"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLowModifier(t *testing.T) {
	got := Process("I should stop SHOUTING (low)")
	want := "I should stop shouting"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCapModifier(t *testing.T) {
	got := Process("Welcome to the Brooklyn bridge (cap)")
	want := "Welcome to the Brooklyn Bridge"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUpWithCount(t *testing.T) {
	got := Process("This is so exciting (up, 2)")
	want := "This is SO EXCITING"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLowWithCount(t *testing.T) {
	got := Process("IT WAS THE (low, 3) winter")
	want := "it was the winter"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCapWithCount(t *testing.T) {
	got := Process("it was the age of foolishness (cap, 6)")
	want := "It Was The Age Of Foolishness"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPunctuationSpacing(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			"I was sitting over there ,and then BAMM !!",
			"I was sitting over there, and then BAMM!!",
		},
		{
			"Punctuation tests are ... kinda boring ,what do you think ?",
			"Punctuation tests are... kinda boring, what do you think?",
		},
	}
	for _, c := range cases {
		got := Process(c.in)
		if got != c.want {
			t.Errorf("Process(%q)\n  got  %q\n  want %q", c.in, got, c.want)
		}
	}
}

func TestQuoteFormatting(t *testing.T) {
	cases := []struct{ in, want string }{
		{
			"I am exactly how they describe me: ' awesome '",
			"I am exactly how they describe me: 'awesome'",
		},
		{
			"As Elton John said: ' I am the most well-known homosexual in the world '",
			"As Elton John said: 'I am the most well-known homosexual in the world'",
		},
	}
	for _, c := range cases {
		got := Process(c.in)
		if got != c.want {
			t.Errorf("Process(%q)\n  got  %q\n  want %q", c.in, got, c.want)
		}
	}
}

func TestArticleCorrection(t *testing.T) {
	cases := []struct{ in, want string }{
		{"There it was. A amazing rock!", "There it was. An amazing rock!"},
		{"There is no greater agony than bearing a untold story inside you.", "There is no greater agony than bearing an untold story inside you."},
	}
	for _, c := range cases {
		got := Process(c.in)
		if got != c.want {
			t.Errorf("Process(%q)\n  got  %q\n  want %q", c.in, got, c.want)
		}
	}
}

func TestFullSample1(t *testing.T) {
	input := "it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair."
	want := "It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair."
	got := Process(input)
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestFullSample2(t *testing.T) {
	input := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	want := "Simply add 66 and 2 and you will see the result is 68."
	got := Process(input)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFullSample3(t *testing.T) {
	input := "There is no greater agony than bearing a untold story inside you."
	want := "There is no greater agony than bearing an untold story inside you."
	got := Process(input)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFullSample4(t *testing.T) {
	input := "Punctuation tests are ... kinda boring ,what do you think ?"
	want := "Punctuation tests are... kinda boring, what do you think?"
	got := Process(input)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
