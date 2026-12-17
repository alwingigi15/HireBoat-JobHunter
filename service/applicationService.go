package service

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/utils"
)

type ApplicationServiceInterface interface {
	AddNewApplication(userId int64, app *models.Application) (int64, error)
	UpdateApplication(userId, id int64, app *models.Application) error
	RecordApplication(userId, jobId int64, email, method string) (int64, error)
	MarkFollowupSent(userId, id int64) error
	FollowupDue(userId int64) ([]*models.FollowupCandidate, error)
	ExportCSV(userId int64, w io.Writer) error
	ExportExcel(userId int64, w io.Writer) error
}

// ApplicationService manages your Applications Sheet and follow-up reminders.
type ApplicationService struct {
}

var validApplicationStatus = map[string]bool{"applied": true, "responded": true, "interview": true, "offer": true, "rejected": true, "closed": true}

// AddNewApplication adds a row you typed yourself to the sheet.
func (s *ApplicationService) AddNewApplication(userId int64, app *models.Application) (int64, error) {
	if strings.TrimSpace(app.Company) == "" {
		return 0, errors.New("company is required")
	}
	if app.AppliedDate == "" {
		app.AppliedDate = utils.Today()
	}
	if !validApplicationStatus[app.Status] {
		app.Status = "applied"
	}
	if app.Method == "" {
		app.Method = "other"
	}
	app.JobId = nil
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	return ApplicationRepo.AddNewApplication(userId, app)
}

func (s *ApplicationService) UpdateApplication(userId, id int64, app *models.Application) error {
	if !validApplicationStatus[app.Status] {
		return errors.New("invalid status")
	}
	if _, err := time.Parse("2006-01-02", app.AppliedDate); err != nil {
		return errors.New("applied_date must be YYYY-MM-DD")
	}
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	return ApplicationRepo.UpdateApplication(userId, id, app)
}

// RecordApplication adds a job to the sheet (after you emailed HR or applied on the website).
func (s *ApplicationService) RecordApplication(userId, jobId int64, email, method string) (int64, error) {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	if existing, err := ApplicationRepo.GetApplicationIdByJob(userId, jobId); err == nil {
		if email != "" {
			ApplicationRepo.UpdateApplicationEmailIfEmpty(userId, existing, email)
		}
		return existing, nil
	}

	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, jobId)
	if err != nil {
		return 0, errors.New("job not found")
	}
	if email == "" {
		email = job.ApplyEmail
	}
	if method == "" {
		method = "portal"
	}
	id, err := ApplicationRepo.AddNewApplication(userId, &models.Application{
		JobId: &jobId, Company: job.Company, Role: job.Title, CompanyEmail: email, Location: job.Location, Source: job.Source,
		JobURL: job.URL, AppliedDate: utils.Today(), Method: method, Status: "applied",
	})
	if err != nil {
		return 0, err
	}
	JobRepo.UpdateJobStatus(userId, jobId, "applied")
	return id, nil
}

// MarkFollowupSent is called after you sent the follow-up email yourself.
func (s *ApplicationService) MarkFollowupSent(userId, id int64) error {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	ok, err := ApplicationRepo.AddFollowup(userId, id)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("application not found")
	}
	return nil
}

// FollowupDue lists applications without a reply that are due for their 1st (≥ days1) or 2nd (≥ days2) follow-up.
func (s *ApplicationService) FollowupDue(userId int64) ([]*models.FollowupCandidate, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	waiting, err := ApplicationRepo.FetchAwaitingApplications(userId)
	if err != nil {
		return nil, err
	}
	due := []*models.FollowupCandidate{}
	for _, c := range waiting {
		switch {
		case c.DaysAgo >= st.FollowupDays2 && c.FollowupCount < 2:
			c.Bucket = "2 weeks"
		case c.DaysAgo >= st.FollowupDays1 && c.FollowupCount < 1:
			c.Bucket = "1 week"
		default:
			continue
		}
		due = append(due, c)
	}
	return due, nil
}

// ---------------- Export (Excel / CSV) ----------------

var sheetHeader = []string{"#", "Date Applied", "Company", "Role", "Company Email", "Location", "Source", "Method", "Status",
	"Days Since Applied", "Follow-ups Sent", "Last Follow-up", "Job URL", "Notes"}

func sheetRow(i int, app *models.Application) []string {
	last := ""
	if app.LastFollowupAt != nil {
		last = *app.LastFollowupAt
	}
	return []string{fmt.Sprint(i + 1), app.AppliedDate, app.Company, app.Role, app.CompanyEmail, app.Location, app.Source, app.Method, app.Status,
		fmt.Sprint(app.DaysSince), fmt.Sprint(app.FollowupCount), last, app.JobURL, app.Notes}
}

func (s *ApplicationService) ExportCSV(userId int64, w io.Writer) error {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	list, err := ApplicationRepo.FetchApplications(userId, "")
	if err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.Write(sheetHeader)
	for i, app := range list {
		cw.Write(sheetRow(i, app))
	}
	cw.Flush()
	return cw.Error()
}

func (s *ApplicationService) ExportExcel(userId int64, w io.Writer) error {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	list, err := ApplicationRepo.FetchApplications(userId, "")
	if err != nil {
		return err
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "Applications"
	f.SetSheetName("Sheet1", sheet)
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"1F3A93"}, Pattern: 1},
	})
	for c, h := range sheetHeader {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	f.SetCellStyle(sheet, "A1", "N1", headerStyle)
	for i, app := range list {
		for c, v := range sheetRow(i, app) {
			cell, _ := excelize.CoordinatesToCellName(c+1, i+2)
			f.SetCellValue(sheet, cell, v)
		}
	}
	widths := []float64{5, 13, 24, 30, 28, 22, 12, 10, 12, 10, 10, 14, 40, 30}
	for c, width := range widths {
		col, _ := excelize.ColumnNumberToName(c + 1)
		f.SetColWidth(sheet, col, col, width)
	}
	f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	if len(list) > 0 {
		f.AutoFilter(sheet, fmt.Sprintf("A1:N%d", len(list)+1), nil)
	}
	return f.Write(w)
}
