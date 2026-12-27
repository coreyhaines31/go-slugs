package slugs_test

import (
	"fmt"

	"github.com/coreyhaines31/go-slugs/slugs"
)

func Example() {
	fmt.Println(slugs.Slugify("Crème Brûlée & Co."))
	fmt.Println(slugs.Slugify("Ærø"))
	fmt.Println(slugs.Slugify("Straße"))
	fmt.Println(slugs.Slugify("Łódź"))
	fmt.Println(slugs.Slugify("Привет мир"))
	fmt.Println(slugs.Slugify("Καλημέρα κόσμε"))

	o := slugs.Options{Separator: slugs.Underscore, MaxLength: 20}
	fmt.Println(slugs.SlugifyWith("A very long article title here", o))
	fmt.Println(slugs.SlugifyWith("Привет мир", slugs.Options{Unicode: true}))
	fmt.Println(slugs.SlugifyWith("Hello World", slugs.Options{KeepCase: true}))

	fmt.Println(slugs.Transliterate("Crème Brûlée & Co."))
	// Output:
	// creme-brulee-co
	// aero
	// strasse
	// lodz
	// privet-mir
	// kalimera-kosme
	// a_very_long_article
	// привет-мир
	// Hello-World
	// Creme Brulee & Co.
}
