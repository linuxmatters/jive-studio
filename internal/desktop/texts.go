package desktop

import "github.com/nicksnyder/go-i18n/v2/i18n"

// Texts that more than one place shows.
var (
	advertText = i18n.Message{
		ID:          "advert",
		Description: "An advertisement in the episode.",
		Other:       "Advert",
	}
	albumText = i18n.Message{
		ID:          "album",
		Description: "The name of a tag in an audio file.",
		Other:       "Album",
	}
	applyText = i18n.Message{
		ID:          "apply",
		Description: "A button that uses the chosen date.",
		Other:       "Apply",
	}
	artistText = i18n.Message{
		ID:          "artist",
		Description: "The name of a tag in an audio file.",
		Other:       "Artist",
	}
	beforeTheBumperText         = i18n.Message{ID: "before-the-bumper", Other: "Before the bumper"}
	calculatingChapterTimesText = i18n.Message{ID: "calculating-chapter-times", Other: "Calculating chapter times…"}
	cancelText                  = i18n.Message{ID: "cancel", Other: "Cancel"}
	checkingRecordingsText      = i18n.Message{ID: "checking-recordings", Other: "Checking recordings"}
	checkingTheModelText        = i18n.Message{ID: "checking-the-model", Other: "Checking the model"}
	chooseExportDestinationText = i18n.Message{ID: "choose-export-destination", Other: "Choose export destination"}
	clearText                   = i18n.Message{ID: "clear", Description: "A button that empties the date.", Other: "Clear"}
	clipsText                   = i18n.Message{
		ID:          "clips",
		Description: "The pieces of music in the episode.",
		Other:       "Clips",
	}
	commentText = i18n.Message{
		ID:          "comment",
		Description: "The name of a tag in an audio file.",
		Other:       "Comment",
	}
	correctTextText = i18n.Message{ID: "correct-text", Other: "Correct text"}
	coverTagsText   = i18n.Message{ID: "cover-tags", Other: "Cover & tags"}
	cutText         = i18n.Message{
		ID:          "cut",
		Description: "A verb. The button that removes the sound.",
		Other:       "Cut",
	}
	cutAudioText = i18n.Message{
		ID:          "cut-audio",
		Description: "A button that removes the selected time from every recording.",
		Other:       "Cut audio",
	}
	cutAllVoicesText   = i18n.Message{ID: "cut-all-voices", Other: "Cut all voices"}
	cutAlsoRemovesText = i18n.Message{
		ID:          "cut-also-removes",
		Description: "Names is a list of presenters, or \"all voices\" or \"other voices\".",
		Other:       "Cut also removes speech from {{.Names}}",
	}
	deleteAskText = i18n.Message{
		ID:          "delete-ask",
		Description: "A button that asks before it deletes.",
		Other:       "Delete…",
	}
	destinationText = i18n.Message{
		ID:          "destination",
		Description: "The folder for the exported files.",
		Other:       "Destination",
	}
	doneText = i18n.Message{ID: "done", Description: "A button that closes the screen.", Other: "Done"}
	editText = i18n.Message{
		ID:          "edit",
		Description: "A verb. The workspace where the producer edits the transcript, and the link to it.",
		Other:       "Edit",
	}
	endText     = i18n.Message{ID: "end", Description: "A noun. The end of the episode.", Other: "End"}
	episodeText = i18n.Message{
		ID:          "episode",
		Description: "The page with the number, title and dates of the episode.",
		Other:       "Episode",
	}
	episodeTitleText = i18n.Message{ID: "episode-title", Other: "Episode title"}
	exportText       = i18n.Message{
		ID:          "export",
		Description: "A verb. The workspace where the producer creates the files.",
		Other:       "Export",
	}
	exportedFilesText = i18n.Message{ID: "exported-files", Other: "Exported files"}
	introText         = i18n.Message{
		ID:          "intro",
		Description: "The music at the start of the episode.",
		Other:       "Intro",
	}
	keepText = i18n.Message{
		ID:          "keep",
		Description: "A button that leaves things as they are, instead of deleting or replacing them.",
		Other:       "Keep",
	}
	keyEnterText = i18n.Message{
		ID:          "key-enter",
		Description: "The Enter or Return key on the keyboard.",
		Other:       "Enter",
	}
	keyEscapeText = i18n.Message{
		ID:          "key-escape",
		Description: "The Escape key as printed on a keyboard.",
		Other:       "Esc",
	}
	keyDownText  = i18n.Message{ID: "key-down", Description: "The down arrow key.", Other: "Down"}
	keyLeftText  = i18n.Message{ID: "key-left", Description: "The left arrow key.", Other: "Left"}
	keyRightText = i18n.Message{ID: "key-right", Description: "The right arrow key.", Other: "Right"}
	keyShiftText = i18n.Message{ID: "key-shift", Description: "The Shift key as printed on the keyboard.", Other: "Shift"}
	keyUpText    = i18n.Message{ID: "key-up", Description: "The up arrow key.", Other: "Up"}
	keySpaceText = i18n.Message{
		ID:          "key-space",
		Description: "The space bar on the keyboard.",
		Other:       "Space",
	}
	monoText = i18n.Message{ID: "mono", Description: "One audio channel.", Other: "Mono"}
	muteText = i18n.Message{
		ID:          "mute",
		Description: "A verb. The button that silences one voice.",
		Other:       "Mute",
	}
	muteNameText = i18n.Message{
		ID:          "mute-name",
		Description: "Name is a presenter.",
		Other:       "Mute {{.Name}}",
	}
	muteNameTipText = i18n.Message{
		ID:          "mute-name-tip",
		Description: "Name is a presenter.",
		Other:       "Mute {{.Name}} without removing time",
	}
	newProfileText  = i18n.Message{ID: "new-profile", Other: "New profile"}
	newProjectText  = i18n.Message{ID: "new-project", Other: "New project"}
	nextChapterText = i18n.Message{ID: "next-chapter", Other: "Next chapter"}
	noCoverText     = i18n.Message{ID: "no-cover", Other: "No cover"}
	noProfileText   = i18n.Message{ID: "no-profile", Other: "No profile"}
	notSetText      = i18n.Message{ID: "not-set", Other: "Not set"}
	onDiskText      = i18n.Message{
		ID:          "on-disk",
		Description: "The file exists in the folder.",
		Other:       "On disk",
	}
	openProjectText = i18n.Message{
		ID:          "open-project",
		Description: "A button, and the title of a file chooser.",
		Other:       "Open project",
	}
	orderText = i18n.Message{
		ID:          "order",
		Description: "A noun. The workspace for the running order: music, segments and chapters.",
		Other:       "Order",
	}
	otherSpeechOverlapsUseCutAllVoicesToText = i18n.Message{
		ID:    "other-speech-overlaps-use-cut-all-voices-to",
		Other: "Other speech overlaps. Use Cut all voices to confirm.",
	}
	outroText = i18n.Message{
		ID:          "outro",
		Description: "The music at the end of the episode.",
		Other:       "Outro",
	}
	pauseText = i18n.Message{
		ID:          "pause",
		Description: "A button that holds the sound. Not the silence between words.",
		Other:       "Pause",
	}
	playText           = i18n.Message{ID: "play", Description: "A button that starts the sound.", Other: "Play"}
	podcastProfileText = i18n.Message{ID: "podcast-profile", Other: "Podcast profile"}
	previewText        = i18n.Message{
		ID:          "preview",
		Description: "The page where the producer listens to the finished episode.",
		Other:       "Preview",
	}
	quitText          = i18n.Message{ID: "quit", Description: "A button that closes Studio.", Other: "Quit"}
	recordingDateText = i18n.Message{ID: "recording-date", Other: "Recording date"}
	recordingsText    = i18n.Message{ID: "recordings", Other: "Recordings"}
	saveText          = i18n.Message{ID: "save", Description: "A button that saves the project.", Other: "Save"}
	savedFileText     = i18n.Message{ID: "saved-file", Other: "Saved {{.File}}"}
	segment1Text      = i18n.Message{
		ID:          "segment-1",
		Description: "The first part of the episode.",
		Other:       "Segment 1",
	}
	showText = i18n.Message{
		ID:          "show",
		Description: "A noun. The workspace with the settings of the podcast show.",
		Other:       "Show",
	}
	showNotesText = i18n.Message{
		ID:          "show-notes",
		Description: "The page with the text to publish on the website of the podcast.",
		Other:       "Show Notes",
	}
	showNotesTemplateText = i18n.Message{ID: "show-notes-template", Other: "Show Notes template"}
	sizeOfSizeText        = i18n.Message{
		ID:          "size-of-size",
		Description: "The progress of a download, such as 200 MB of 1.5 GB.",
		Other:       "{{.Size}} of {{.Total}}",
	}
	sourceTimeText = i18n.Message{
		ID:          "source-time",
		Description: "A time in the recordings, before the edits.",
		Other:       "Source {{.Time}}",
	}
	speedText  = i18n.Message{ID: "speed", Other: "Speed"}
	statusText = i18n.Message{ID: "status", Other: "Status"}
	stereoText = i18n.Message{ID: "stereo", Description: "Two audio channels.", Other: "Stereo"}
	syncText   = i18n.Message{
		ID:          "sync",
		Description: "A noun. The sound that lines up the recordings of the presenters.",
		Other:       "Sync",
	}
	thumbnailText = i18n.Message{
		ID:          "thumbnail",
		Description: "The small picture for the video.",
		Other:       "Thumbnail",
	}
	titleText            = i18n.Message{ID: "title", Description: "The title of an episode.", Other: "Title"}
	tryAgainText         = i18n.Message{ID: "try-again", Other: "Try again"}
	undoText             = i18n.Message{ID: "undo", Other: "Undo"}
	videoDescriptionText = i18n.Message{
		ID:          "video-description",
		Description: "The page with the text to publish below the video.",
		Other:       "Video Description",
	}
	videoTitleText = i18n.Message{ID: "video-title", Other: "Video title"}
)
