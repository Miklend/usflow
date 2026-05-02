package usecase

func RequiredLikes(membersCount int) int {
	if membersCount <= 0 {
		return 0
	}
	return (membersCount / 2) + 1
}

func IsMajorityMatched(likesCount, membersCount int) bool {
	return likesCount > membersCount/2
}

