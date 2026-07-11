package models

type File struct {
    Path    string
    Content string
    Flows   []Flow
}

type Flow struct {
    Name      string
    StartLine int
    EndLine   int
}

type Project struct {
    RootPath string
    Files    []File
}
