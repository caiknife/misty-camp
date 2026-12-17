package services

// DownloadService exposes download operations to the frontend.
type DownloadService struct{}

func NewDownloadService() *DownloadService {
	return &DownloadService{}
}

func (ds *DownloadService) StartDownload(url string) (string, error) {
	task, err := NewTask(url)
	if err != nil {
		return "", err
	}
	err = task.Start()
	if err != nil {
		return "", err
	}
	return "", nil
}
