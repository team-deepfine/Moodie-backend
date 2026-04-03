package handler

type Handlers struct {
	Auth   *AuthHandler
	User   *UserHandler
	Record *RecordHandler
	Tag    *TagHandler
}
