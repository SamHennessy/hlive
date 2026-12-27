package guikit

func TextSM(text string) *PTag {
	return P().Class("text-sm").Add(text)
}

func TextBase(text string) *PTag {
	return P().Class("text-base").Add(text)
}

func TextLG(text string) *PTag {
	return P().Class("text-lg").Add(text)
}

func TextXL(text string) *PTag {
	return P().Class("text-xl").Add(text)
}

func Text2XL(text string) *PTag {
	return P().Class("text-2xl").Add(text)
}
