package main

import (
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type verifyNameTestCase struct {
	name              string // Test case description
	candidateName     string // First parameter to verifyName
	lastNameGenerated string // Second parameter to verifyName
	expectedMatch     bool   // Expected match result
}

func TestVerifyName_Integration(t *testing.T) {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		t.Fatal("Error loading .env file:", err)
	}

	// Initialize OpenAI client
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Fatal("OPENAI_API_KEY not set in environment")
	}
	client := openai.NewClient(option.WithAPIKey(apiKey))

	testCases := []verifyNameTestCase{
		// Expected Matches (1-18)
		{
			name:              "Tyler_Bliha_vs_Tlyer_Bilha",
			candidateName:     "Tlyer Bilha",
			lastNameGenerated: "Tyler Bliha",
			expectedMatch:     true,
		},
		{
			name:              "Al-Hilal_vs_alhilal",
			candidateName:     "alhilal",
			lastNameGenerated: "Al-Hilal",
			expectedMatch:     true,
		},
		{
			name:              "Dargulov_vs_Darguloff",
			candidateName:     "Darguloff",
			lastNameGenerated: "Dargulov",
			expectedMatch:     true,
		},
		{
			name:              "Bob_Ellensworth_vs_Robert_Ellensworth",
			candidateName:     "Robert Ellensworth",
			lastNameGenerated: "Bob Ellensworth",
			expectedMatch:     true,
		},
		{
			name:              "Mohammed_Al_Fayed_vs_Muhammad_Alfayed",
			candidateName:     "Muhammad Alfayed",
			lastNameGenerated: "Mohammed Al Fayed",
			expectedMatch:     true,
		},
		{
			name:              "Sarah_OConnor_vs_Sara_Oconnor",
			candidateName:     "Sara Oconnor",
			lastNameGenerated: "Sarah O'Connor",
			expectedMatch:     true,
		},
		{
			name:              "Jonathon_Smith_vs_Jonathan_Smith",
			candidateName:     "Jonathan Smith",
			lastNameGenerated: "Jonathon Smith",
			expectedMatch:     true,
		},
		{
			name:              "Abdul_Rahman_ibn_Saleh_vs_Abdulrahman_ibn_Saleh",
			candidateName:     "Abdulrahman ibn Saleh",
			lastNameGenerated: "Abdul Rahman ibn Saleh",
			expectedMatch:     true,
		},
		{
			name:              "Al_Hassan_Al_Saud_vs_Al-Hasan_Al_Saud",
			candidateName:     "Al-Hasan Al Saud",
			lastNameGenerated: "Al Hassan Al Saud",
			expectedMatch:     true,
		},
		{
			name:              "Katherine_McDonald_vs_Catherine_Macdonald",
			candidateName:     "Catherine Macdonald",
			lastNameGenerated: "Katherine McDonald",
			expectedMatch:     true,
		},
		{
			name:              "Yusuf_Al_Qasim_vs_Youssef_Alkasim",
			candidateName:     "Youssef Alkasim",
			lastNameGenerated: "Yusuf Al Qasim",
			expectedMatch:     true,
		},
		{
			name:              "Steven_Johnson_vs_Stephen_Jonson",
			candidateName:     "Stephen Jonson",
			lastNameGenerated: "Steven Johnson",
			expectedMatch:     true,
		},
		{
			name:              "Alexander_Petrov_vs_Aleksandr_Petrof",
			candidateName:     "Aleksandr Petrof",
			lastNameGenerated: "Alexander Petrov",
			expectedMatch:     true,
		},
		{
			name:              "Jean-Luc_Picard_vs_Jean_Luc_Picard",
			candidateName:     "Jean Luc Picard",
			lastNameGenerated: "Jean-Luc Picard",
			expectedMatch:     true,
		},
		{
			name:              "Mikhail_Gorbachov_vs_Mikhail_Gorbachev",
			candidateName:     "Mikhail Gorbachev",
			lastNameGenerated: "Mikhail Gorbachov",
			expectedMatch:     true,
		},
		{
			name:              "Elizabeth_Turner_vs_Liz_Turner",
			candidateName:     "Liz Turner",
			lastNameGenerated: "Elizabeth Turner",
			expectedMatch:     true,
		},
		{
			name:              "Omar_ibn_Al_Khattab_vs_Omar_Ibn_Alkhattab",
			candidateName:     "Omar Ibn Alkhattab",
			lastNameGenerated: "Omar ibn Al Khattab",
			expectedMatch:     true,
		},
		{
			name:              "Sean_OBrien_vs_Shawn_Obrien",
			candidateName:     "Shawn Obrien",
			lastNameGenerated: "Sean O'Brien",
			expectedMatch:     true,
		},

		// Expected Non-Matches (19-30)
		{
			name:              "Emanuel_Oscar_vs_Belinda_Oscar",
			candidateName:     "Belinda Oscar",
			lastNameGenerated: "Emanuel Oscar",
			expectedMatch:     false,
		},
		{
			name:              "Michael_Thompson_vs_Michelle_Thompson",
			candidateName:     "Michelle Thompson",
			lastNameGenerated: "Michael Thompson",
			expectedMatch:     false,
		},
		{
			name:              "Ali_Hassan_vs_Hassan_Ali",
			candidateName:     "Hassan Ali",
			lastNameGenerated: "Ali Hassan",
			expectedMatch:     false,
		},
		{
			name:              "John_Smith_vs_James_Smith",
			candidateName:     "James Smith",
			lastNameGenerated: "John Smith",
			expectedMatch:     false,
		},
		{
			name:              "Abdullah_ibn_Omar_vs_Omar_ibn_Abdullah",
			candidateName:     "Omar ibn Abdullah",
			lastNameGenerated: "Abdullah ibn Omar",
			expectedMatch:     false,
		},
		{
			name:              "Maria_Gonzalez_vs_Mario_Gonzalez",
			candidateName:     "Mario Gonzalez",
			lastNameGenerated: "Maria Gonzalez",
			expectedMatch:     false,
		},
		{
			name:              "Christopher_Nolan_vs_Christian_Nolan",
			candidateName:     "Christian Nolan",
			lastNameGenerated: "Christopher Nolan",
			expectedMatch:     false,
		},
		{
			name:              "Ahmed_Al_Rashid_vs_Ahmed_Al_Rashidi",
			candidateName:     "Ahmed Al Rashidi",
			lastNameGenerated: "Ahmed Al Rashid",
			expectedMatch:     false,
		},
		{
			name:              "Samantha_Lee_vs_Samuel_Lee",
			candidateName:     "Samuel Lee",
			lastNameGenerated: "Samantha Lee",
			expectedMatch:     false,
		},
		{
			name:              "Ivan_Petrov_vs_Ilya_Petrov",
			candidateName:     "Ilya Petrov",
			lastNameGenerated: "Ivan Petrov",
			expectedMatch:     false,
		},
		{
			name:              "Fatima_Zahra_vs_Zahra_Fatima",
			candidateName:     "Zahra Fatima",
			lastNameGenerated: "Fatima Zahra",
			expectedMatch:     false,
		},
		{
			name:              "William_Carter_vs_Liam_Carter",
			candidateName:     "Liam Carter",
			lastNameGenerated: "William Carter",
			expectedMatch:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			match, confidence, reason, err := verifyName(client, tc.candidateName, tc.lastNameGenerated)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Log the results for debugging purposes
			t.Logf("Candidate: %s | Target: %s | Match: %v | Confidence: %d | Reason: %s",
				tc.candidateName, tc.lastNameGenerated, match, confidence, reason)

			if match != tc.expectedMatch {
				t.Errorf("match mismatch: got %v, want %v (confidence: %d, reason: %s)",
					match, tc.expectedMatch, confidence, reason)
			}
		})
	}
}
