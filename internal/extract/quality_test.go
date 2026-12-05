
package extract

import "testing"

func TestExampleComTextIsBillable(t *testing.T) {
	text := "This domain is for use in documentation examples without needing permission. Avoid use in operations."

	if err := evaluateQuality(text); err != nil {
		t.Fatalf("example.com should be usable, got error: %v", err)
	}
}

func TestAmazonNavigationTextIsNotBillable(t *testing.T) {
	text := "Shop gifts by categoryHoliday deals for all Discover books you can't put down Shop holiday dealsUp to 45% off 4+ star gifts Holiday decor for every room K-BeautyGet glass skin Shop fashion Customer Service About Amazon Conditions of Use Privacy Notice Consumer Health Data Privacy Disclosure Your Ads Privacy Choices © 1996-2026, Amazon.com, Inc. or its affiliates"

	if err := evaluateQuality(text); err != ErrNavigationOnly {
		t.Fatalf("Amazon navigation should be rejected as navigation_only, got: %v", err)
	}
}

func TestQualityMinimumCharacters(t *testing.T) {
	text := "This text has fewer than eighty characters."

	if err := evaluateQuality(text); err != ErrLowQuality {
		t.Fatalf("expected insufficient content, got: %v", err)
	}
}

func TestQualityMinimumWords(t *testing.T) {
	text := "One two three four five six seven eight nine ten eleven twelve thirteen fourteen."

	if err := evaluateQuality(text); err != ErrLowQuality {
		t.Fatalf("expected insufficient content, got: %v", err)
	}
}

func TestNavigationDetectionCaseInsensitive(t *testing.T) {
	text := "SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals SHOP deals."

	if err := evaluateQuality(text); err != ErrNavigationOnly {
		t.Fatalf("expected navigation-only rejection, got: %v", err)
	}
}