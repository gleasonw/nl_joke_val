# Do dashboard spike clips contain the moment that set chat off?

84 dashboard spikes (top 4 emotes per stream day, 21 stream days: 2025-11-17 to 2025-12-04 and 2026-12-03 to 2026-12-11).
For each spike, the chosen clip and its neighbours (the clips made 20s before and 10s after) were downloaded, aligned by audio
cross-correlation, stitched into ~60s of audio, and transcribed with Whisper (small.en). Each transcript was then read next to
the emote's per-10s chat counts. Verdicts are one reader's judgement from transcripts, not from watching video.

Times are seconds into the chosen clip (open the link and seek there).

| Verdict | Count | Meaning |
|---|---|---|
| IN | 50 | statement and its setup are both inside the chosen clip |
| SETUP CUT | 6 | statement is inside, but the setup it answers starts before the clip |
| VISUAL | 13 | trigger is on screen (gameplay, video); NL's reaction to it is inside the clip |
| MISS | 0 | trigger is in a neighbouring clip, not the chosen one |
| UNCLEAR | 12 | couldn't identify the trigger (mostly weak spikes or silent stretches) |
| NO CLIP | 3 | a clip was no longer available |

| # | Day | Emote | Clip made (UTC) | Verdict | Trigger | Clip |
|---|---|---|---|---|---|---|
| 1 | 2026-12-11 | Classic | 20:07:42 | UNCLEAR | no clear trigger in the audio | [clip](https://clips.twitch.tv/CuteGrotesqueOryxHeyGuys-Wad5WpKwJCLyimJj) |
| 2 | 2026-12-11 | ICANT | 19:55:52 | SETUP CUT | punchline 'dip me penis in a beer' ~0:04; the prompt it answers is ~3s before the clip starts | [clip](https://clips.twitch.tv/EncouragingBigWasabiNinjaGrumpy-eUoLQyGbsBXZr2dM) |
| 3 | 2026-12-11 | LUL | 19:37:32 | UNCLEAR | weak spike | [clip](https://clips.twitch.tv/HungryCuriousChickpeaTriHard-TsKkn4x_YKKm3YLA) |
| 4 | 2026-12-11 | Cereal | 17:17:12 | VISUAL | gameplay moment; NL's reaction and lead-in are inside | [clip](https://clips.twitch.tv/SavoryWimpyJellyfishKreygasm-REhC0k6UXokulrJY) |
| 5 | 2026-12-10 | ICANT | 19:00:42 | IN | horoscope bit; setup and punchline inside | [clip](https://clips.twitch.tv/CooperativeColdbloodedMulePoooound-Sr_sjqHukqgjZ-0p) |
| 6 | 2026-12-10 | Cereal | 18:05:52 | IN | setup and payoff inside | [clip](https://clips.twitch.tv/PlumpBlitheCougarRuleFive-3A8OFAeeUZAzluUo) |
| 7 | 2026-12-10 | NOOO | 17:56:32 | IN | 'oh no' ~0:25, lead-in inside | [clip](https://clips.twitch.tv/GentleDepressedPeppermintKeyboardCat-myfKypeXnBydSKFK) |
| 8 | 2026-12-10 | LUL | 16:06:12 | UNCLEAR | weak spike | [clip](https://clips.twitch.tv/RefinedYummyPeafowlPeteZarollTie-90fxBOf551NHoT0Y) |
| 9 | 2026-12-09 | ICANT | 20:05:42 | IN | wobble / HWE bit; setup and payoff inside | [clip](https://clips.twitch.tv/ViscousOddTubersGOWSkull-cfwtmPC3QaaNyn8G) |
| 10 | 2026-12-09 | NOOO | 19:09:32 | IN | Chibley GTA delay ~0:09-0:17 | [clip](https://clips.twitch.tv/PlausibleSmoggyJuiceTheThing-dZDz1JWMVr6dtGZk) |
| 11 | 2026-12-09 | LETSGO | 18:18:22 | IN | setup and payoff inside | [clip](https://clips.twitch.tv/DarlingExpensiveReubenSMOrc-fANHVo9UpxpWmiqW) |
| 12 | 2026-12-09 | Cereal | 17:35:52 | IN | 'thank you Don Quixote' ~0:21 | [clip](https://clips.twitch.tv/RoughPowerfulCurryVoteNay-BXMGeMjiQz3IO3HR) |
| 13 | 2026-12-08 | Cereal | 19:26:42 | VISUAL | gameplay (mine shot) ~0:10-0:20 | [clip](https://clips.twitch.tv/IgnorantHandsomeBaboonYee-CiBziLeIvPUGH5hF) |
| 14 | 2026-12-08 | NOOO | 19:04:12 | IN | flowerpot reveal ~0:18-0:25 | [clip](https://clips.twitch.tv/AmusedBetterCougarCharlietheUnicorn-yA3ZRZEEMLfC3buk) |
| 15 | 2026-12-08 | LETSGO | 17:43:12 | IN | wave / promotion ~0:24 | [clip](https://clips.twitch.tv/CooperativeGrossScallionPraiseIt-wjBMVeYubuys6WOS) |
| 16 | 2026-12-08 | ICANT | 17:42:42 | IN | 'your wife should always be your number one stan' ~0:23, setup from ~0:12 | [clip](https://clips.twitch.tv/HonestSpeedyPenguinTBCheesePull-eULH9Czr7R_2GuI3) |
| 17 | 2026-12-07 | ICANT | 20:24:25 | IN | 'buff Hitler' comment ~0:01-0:27 | [clip](https://clips.twitch.tv/ConfidentBlatantStarlingOSfrog-ReNYTwnelvpZIAC2) |
| 18 | 2026-12-07 | NOOO | 19:14:15 | IN | wheel spin, 'too much juice' / 'get her off the show' ~0:01-0:26 | [clip](https://clips.twitch.tv/SteamyFilthyMilkThisIsSparta-pUkD4V-v0-SHkRHR) |
| 19 | 2026-12-07 | Cereal | 19:11:55 | IN | wheel stopping short ~0:13-0:21 | [clip](https://clips.twitch.tv/AltruisticAmusedWhalePMSTwin-0E81pqwJLfiBsUel) |
| 20 | 2026-12-07 | LETSGO | 17:56:05 | IN | price guess, 'she's wrong' ~0:20-0:28 | [clip](https://clips.twitch.tv/SaltySmoggySpaghettiArsonNoSexy-AYVSzqpd_Viu6p9e) |
| 21 | 2026-12-04 | Cereal | 20:57:33 | VISUAL | gameplay; 'holy cow' ~0:28, late in the clip | [clip](https://clips.twitch.tv/SneakySuperLorisOpieOP-RbQqvL8g4BL7DFJ5) |
| 22 | 2026-12-04 | ICANT | 19:48:33 | UNCLEAR | Metacritic argument ~0:00-0:07, then silence | [clip](https://clips.twitch.tv/ArbitraryGloriousGalagoTBCheesePull-cAVVuLscSl4OYxmt) |
| 23 | 2026-12-04 | LUL | 19:48:33 | UNCLEAR | same clip as #22; weak LUL | [clip](https://clips.twitch.tv/ArbitraryGloriousGalagoTBCheesePull-cAVVuLscSl4OYxmt) |
| 24 | 2026-12-04 | LETSGO | 18:56:04 | IN | deadlock, 'never going to happen' ~0:00-0:27 | [clip](https://clips.twitch.tv/DarkSnappyLegWutFace-8bS6uLk8Ea5rPFBC) |
| 25 | 2026-12-03 | ICANT | 18:52:53 | NO CLIP | chosen clip no longer available | [clip](https://clips.twitch.tv/CloudyProtectivePoxTBTacoRight-RF0QKe_WcliQkbOP) |
| 26 | 2026-12-03 | ratJAM | 18:46:03 | NO CLIP | neighbouring clip unavailable, not transcribed | [clip](https://clips.twitch.tv/BenevolentPrettiestCrabsFutureMan-tYMC6W9M1BeYmvwW) |
| 27 | 2026-12-03 | Cereal | 17:07:13 | IN | Gretzky trivia: question ~0:02, answer / 'oh baby' ~0:10-0:25 | [clip](https://clips.twitch.tv/TolerantSavageKeyboardWOOP-jH7dybBAhK6glXxM) |
| 28 | 2026-12-03 | LETSGO | 16:18:43 | IN | 298,000 viewers ~0:21 | [clip](https://clips.twitch.tv/GrotesqueFancyChickpeaMoreCowbell-eooABWbcnwz1JmL0) |
| 29 | 2025-12-04 | LUL | 18:15:55 | UNCLEAR | weak spike | [clip](https://clips.twitch.tv/IntelligentHandsomeGalagoWTRuck-B_Ij_Zso0L0ezcMf) |
| 30 | 2025-12-04 | Cinema | 18:03:35 | VISUAL | several bursts; 'red firework' ~0:20 | [clip](https://clips.twitch.tv/AthleticLittleShrewLeeroyJenkins-K2KZLCh0HESCIdir) |
| 31 | 2025-12-04 | ICANT | 18:03:15 | VISUAL | 'friendly, friendly' standoff ~0:00-0:20 | [clip](https://clips.twitch.tv/ConcernedSmallAlbatrossWholeWheat-cXgfQvE3thvOrk-L) |
| 32 | 2025-12-04 | NOOO | 17:43:05 | IN | kill-or-spare choice, 'should I finish him off?' ~0:15; 'got him' right at the end | [clip](https://clips.twitch.tv/BloodyRenownedFinchKappa-_Q2SlqnbuyAuReUJ) |
| 33 | 2025-12-03 | Sure | 20:30:05 | IN | 'you are playing Apex, right?' / 'I believe that' ~0:17-0:24 | [clip](https://clips.twitch.tv/UninterestedTacitStrawberryHotPokket-PCdZ3H7HmcfljwZ8) |
| 34 | 2025-12-03 | Cinema | 20:19:25 | VISUAL | 'I would become the Joker' ~0:04-0:16, then a silent moment | [clip](https://clips.twitch.tv/ExpensiveTangentialLampDoggo-TMCEVwzBr8tw4djH) |
| 35 | 2025-12-03 | ICANT | 19:27:05 | IN | 'don't close the door!' ~0:06-0:20 | [clip](https://clips.twitch.tv/PeacefulAstuteYogurtCeilingCat-cbx4LOskYojutOuF) |
| 36 | 2025-12-03 | LUL | 18:30:55 | NO CLIP | chosen clip no longer available | [clip](https://clips.twitch.tv/SwissColorfulMagpieItsBoshyTime-Xw-iKA9XJ9ww1WkQ) |
| 37 | 2025-12-02 | LUL | 19:47:06 | UNCLEAR | weak spike | [clip](https://clips.twitch.tv/SecretiveGiantGaurPartyTime-Gd2_auOmC2gcWpeE) |
| 38 | 2025-12-02 | Classic | 18:43:46 | IN | 'there's no way, right?' ... 'I took the moral victories' ~0:07-0:28 | [clip](https://clips.twitch.tv/EsteemedVibrantCroissantTBTacoRight-jOkBgrMe16E1tsnd) |
| 39 | 2025-12-02 | LETSGO | 18:19:26 | IN | 'Sigur Ros when they forget the lyrics' / the save ~0:17-0:27 | [clip](https://clips.twitch.tv/PoorFaintPeppermintMikeHogu-m3VS7HfarMxRnUYe) |
| 40 | 2025-12-02 | ICANT | 18:16:16 | SETUP CUT | 'when they're on my team, that's all I want' ~0:21; 'I'm just noticing a pattern' is ~9s before the clip | [clip](https://clips.twitch.tv/RefinedUnusualJellyfishMoreCowbell-pnV8zQhYHeJPUEyq) |
| 41 | 2025-12-01 | Cereal | 20:44:36 | IN | 'Turkey ... we actually won' ~0:14-0:26 | [clip](https://clips.twitch.tv/BigFragileButterBatChest-qDBruwlK2phbq-Df) |
| 42 | 2025-12-01 | GLUE | 20:10:56 | VISUAL | 'not Germany because Germany has privacy laws' ~0:03-0:10, then silence | [clip](https://clips.twitch.tv/CuteDelightfulSwallowKappa-S1hLArlIAS7mREd-) |
| 43 | 2025-12-01 | LETSGO | 19:57:46 | UNCLEAR | chat burst lines up with a silent stretch | [clip](https://clips.twitch.tv/DaintyHonestDadOpieOP-AZxi7ePwr7uP4Jqy) |
| 44 | 2025-12-01 | ICANT | 19:50:15 | IN | 'loner alpha? isn't that just sigma?' ~0:20-0:28 | [clip](https://clips.twitch.tv/VenomousBoldMonkeyFunRun-wRl7CWlfqzEbuGxi) |
| 45 | 2025-11-28 | Cinema | 19:19:14 | IN | 'welcome to Cinematica' ~0:15-0:24 | [clip](https://clips.twitch.tv/BadRepletePigeonOSfrog-n8jpkZa9SsMTkC0F) |
| 46 | 2025-11-28 | ICANT | 19:05:04 | VISUAL | old SNES commercial ~0:09-0:16 | [clip](https://clips.twitch.tv/TemperedTubularLarkVoHiYo-7XPWLvu8owDc1IQr) |
| 47 | 2025-11-28 | Cereal | 18:26:14 | IN | 'Whoa! Cate! first girl in Video in Arcade Top 10 history' ~0:15-0:21 | [clip](https://clips.twitch.tv/FaithfulSmoothCrabKeepo-UKNH8wRXEdcYYd1s) |
| 48 | 2025-11-28 | LETSGO | 17:16:34 | UNCLEAR | music chat, no clear trigger | [clip](https://clips.twitch.tv/ObedientSpookyMarjoramBleedPurple-ZU7RfRj66ZhgABlG) |
| 49 | 2025-11-27 | ICANT | 21:47:24 | IN | 'Mortadella sucks ... you baited me to death' ~0:03-0:16 | [clip](https://clips.twitch.tv/RelatedSquareRadicchioRuleFive-Q6ek1xLBWzYxa2kQ) |
| 50 | 2025-11-27 | Classic | 21:17:44 | SETUP CUT | mustard video: setup ~3s before the clip, payoff ~0:10-0:20 | [clip](https://clips.twitch.tv/ConfidentRoughPonyDancingBanana-ZTs6R4gC1YSZRYCo) |
| 51 | 2025-11-27 | LETSGO | 19:26:14 | IN | 'dude, we go again' ~0:22 | [clip](https://clips.twitch.tv/EnthusiasticSmellyAnacondaSMOrc-E--lf4PwelmA9CR-) |
| 52 | 2025-11-27 | CAUGHT | 18:52:54 | SETUP CUT | 'I saw you, pink name ... get baited' ~0:16-0:23; the bait it answers is in the 20s before the clip | [clip](https://clips.twitch.tv/TenaciousSparklingGrassPeanutButterJellyTime-RIRpQhaCPvqjW9wn) |
| 53 | 2025-11-26 | LETSGO | 21:04:16 | IN | Chibley's new PC, the doorbell ~0:04-0:15 | [clip](https://clips.twitch.tv/AmusedArtsyGazelleNononoCat-V_YkO4EnnSoV9bgg) |
| 54 | 2025-11-26 | LUL | 20:13:26 | IN | 'unrelated, my wife has a new computer arriving today' ~0:19 (weak spike) | [clip](https://clips.twitch.tv/BashfulFrozenLyrebirdRlyTho-PV5o49qROeC4kG16) |
| 55 | 2025-11-26 | CAUGHT | 18:56:16 | IN | 'speak a little dad voice to him. Hey.' ~0:15 | [clip](https://clips.twitch.tv/OutstandingRoundChimpanzeeKappaWealth-NbLFXHckgpGkKqsc) |
| 56 | 2025-11-26 | ICANT | 18:40:06 | IN | 'smartest thing Kanye West ever said' ~0:07-0:17 | [clip](https://clips.twitch.tv/ViscousBetterDeerPeteZarollTie-y4louUUkspFYaciX) |
| 57 | 2025-11-25 | CAUGHT | 21:57:46 | IN | 'Librarian, I see you posting videos ...' ~0:20-0:28 | [clip](https://clips.twitch.tv/NastyDependableBatBudStar-wr5FxXlwpDo9NS7J) |
| 58 | 2025-11-25 | ICANT | 20:38:06 | IN | 'I lost tic-tac-toe' ~0:14-0:28 | [clip](https://clips.twitch.tv/DrabBoredTeaWoofer-1O9aefxcZuczmpw9) |
| 59 | 2025-11-25 | Cereal | 19:44:56 | IN | Ludacris word bit ~0:01-0:28 | [clip](https://clips.twitch.tv/AwkwardThoughtfulPeafowlDerp-OlpfaKGMy42iP0KJ) |
| 60 | 2025-11-25 | LETSGO | 17:30:59 | IN | 'this could be big ... Yes!' ~0:11-0:25 | [clip](https://clips.twitch.tv/TenaciousFaintVelociraptorVoHiYo-z3moHhNnlQOG3KPo) |
| 61 | 2025-11-24 | Cinema | 19:34:33 | IN | 'fuck yes!' / 'it's a new game!' ~0:11-0:28 | [clip](https://clips.twitch.tv/DarkAgitatedKumquatDuDudu-_KNmioMavZhVu_jP) |
| 62 | 2025-11-24 | monkaS | 18:58:33 | IN | 'I was trying to bomb people ... did you just incriminate yourself?' ~0:18-0:26 | [clip](https://clips.twitch.tv/FrozenAcceptableSwordTheTarFu-wdXcc80Ki8vpUPyp) |
| 63 | 2025-11-24 | Cereal | 18:02:33 | VISUAL | movie-rating guesses ~0:02-0:25; trigger not clear from speech | [clip](https://clips.twitch.tv/DelightfulAdventurousPorpoiseAllenHuhu-8Pdrm2snMnyeMBTQ) |
| 64 | 2025-11-24 | ICANT | 17:33:13 | SETUP CUT | poem reading starts before the clip; 'that one's mine, I went too far' ~0:12-0:27 | [clip](https://clips.twitch.tv/HilariousTriangularRedpandaLitty-P17WeC5NqJtvUkXI) |
| 65 | 2025-11-21 | CAUGHT | 20:15:43 | UNCLEAR | sparse speech where the burst lines up | [clip](https://clips.twitch.tv/BillowingAbstruseDoveHumbleLife-_LMwrKMq8l5ZJRVT) |
| 66 | 2025-11-21 | LETSGO | 19:19:33 | IN | 'let's watch Video in Arcade Top 10 on Monday' ~0:04-0:16 | [clip](https://clips.twitch.tv/GiantTenaciousToadTakeNRG-vBLC-LBXCCOBk7Lt) |
| 67 | 2025-11-21 | ICANT | 18:03:33 | IN | daughter's poop drawing ~0:09-0:28 | [clip](https://clips.twitch.tv/CalmColorfulSandstormTBTacoRight-uLmW-p9ZM7Cpx5Bk) |
| 68 | 2025-11-21 | Cereal | 17:33:03 | IN | 'V for Vendetta 7.6 ... oh, it's way higher' ~0:20-0:25 | [clip](https://clips.twitch.tv/WanderingSuspiciousBorkTinyFace-jwHcEidvdDMFrDT0) |
| 69 | 2025-11-20 | ICANT | 19:54:53 | UNCLEAR | garbled game dialogue | [clip](https://clips.twitch.tv/CharmingBeautifulParrotDancingBanana-FKog3NkKJU3PG0iq) |
| 70 | 2025-11-20 | Cinema | 19:47:33 | VISUAL | 'did you hear that sound?' ~0:00, silence, 'holy shit, this might be awesome' ~0:17 | [clip](https://clips.twitch.tv/CheerfulDeliciousSoybeanThisIsSparta-5fAsnfORVtx3NdC1) |
| 71 | 2025-11-20 | LETSGO | 19:02:43 | IN | 'I can move the needle ... Yes. Yes.' ~0:09-0:27 | [clip](https://clips.twitch.tv/AffluentSillyChinchillaUnSane-L10g8v8R6eCYRNF0) |
| 72 | 2025-11-20 | Cereal | 17:37:23 | IN | 'Italy's adjacent ... San Marino. Oh!' ~0:13-0:26 | [clip](https://clips.twitch.tv/LaconicNurturingSoybeanRiPepperonis-DxuM_gvpds85oA54) |
| 73 | 2025-11-19 | ICANT | 22:01:13 | VISUAL | sustained chat; game content ~0:06-0:28 | [clip](https://clips.twitch.tv/SmoggyFurtivePandaKevinTurtle-sXlig4BtkESZCXUB) |
| 74 | 2025-11-19 | Looking | 20:43:23 | VISUAL | character reveal, 'holy shit' ~0:11, 'I've made a huge mistake' ~0:27 | [clip](https://clips.twitch.tv/BoxyColorfulSwallowPicoMause-GuEphFSeCcA9gQuW) |
| 75 | 2025-11-19 | CAUGHT | 20:41:13 | UNCLEAR | silent where the burst lines up | [clip](https://clips.twitch.tv/TentativeTrappedAxeKippa-VdktDT_xCqN3dz6A) |
| 76 | 2025-11-19 | LETSGO | 19:09:23 | IN | content warning, 'let's let it fly' ~0:03-0:27 | [clip](https://clips.twitch.tv/ExquisiteCredulousPorcupineBloodTrail-8wX6b77Cd8qZJJAr) |
| 77 | 2025-11-18 | LETSGO | 21:57:43 | VISUAL | ping pong rally, 'Yes! Yes! Yes!' ~0:20-0:24 | [clip](https://clips.twitch.tv/RelievedHedonisticStarTheRinger-KrQPx0owFn5ZTXcq) |
| 78 | 2025-11-18 | ICANT | 21:45:53 | IN | 'don't tell me they kicked me out for going back to menu' ~0:13-0:24 | [clip](https://clips.twitch.tv/ShortAbrasiveWormHeyGirl-jTjfKXHO4jT8Q8bP) |
| 79 | 2025-11-18 | Cereal | 18:30:53 | IN | angle math, 'two hundred sixty three ... holy fuck' ~0:10-0:21 | [clip](https://clips.twitch.tv/WildAcceptableScallionOSsloth-jpppW_1XDETNVoZC) |
| 80 | 2025-11-18 | Classic | 17:55:13 | IN | 'let me guess, I'm in the gulag with the spray paint can' ~0:10-0:25 | [clip](https://clips.twitch.tv/CleverPleasantPuppyTBTacoRight-bncjvpwuNolysMAS) |
| 81 | 2025-11-17 | ICANT | 19:17:05 | SETUP CUT | reading his own chat rules, starts ~6s before the clip; 'one of the biggest lies I've ever told' ~0:28 | [clip](https://clips.twitch.tv/HumbleSeductiveGorillaRaccAttack-W6u4cktpJR0d4hwQ) |
| 82 | 2025-11-17 | Cereal | 19:02:05 | IN | 'maybe it's Eternal Sunshine' ~0:15 | [clip](https://clips.twitch.tv/TardyAntsyAnacondaCorgiDerp-9coa4a_jVgvHBZqJ) |
| 83 | 2025-11-17 | LETSGO | 18:50:15 | IN | Mayors of New York ~0:13-0:27 | [clip](https://clips.twitch.tv/WimpyProudPuddingHassaanChop-103qAmNGw_VzWeJa) |
| 84 | 2025-11-17 | CAUGHT | 18:42:35 | IN | 'alt-tab, type something to bait, back to the spreadsheets' ~0:11-0:23 | [clip](https://clips.twitch.tv/ConcernedPiercingDotterelKeyboardCat-4lzvQBJN8d58r3ee) |
