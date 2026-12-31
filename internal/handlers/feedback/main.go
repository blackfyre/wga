package feedback

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/blackfyre/wga/internal/assets/templ/components"
	"github.com/blackfyre/wga/internal/buildinfo"
	"github.com/blackfyre/wga/internal/config"
	"github.com/blackfyre/wga/internal/constants"
	"github.com/blackfyre/wga/internal/errs"
	"github.com/blackfyre/wga/internal/logging"
	"github.com/blackfyre/wga/internal/utils"
	"github.com/blackfyre/wga/internal/validation"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

const feedbackMessageLimit = 600

type feedbackForm struct {
	Category      string `json:"category" form:"category" query:"category"`
	Email         string `json:"email" form:"sender_email" query:"email"`
	Message       string `json:"message" form:"message" query:"message"`
	Name          string `json:"name" form:"sender_name" query:"name"`
	HoneyPotName  string `json:"honey_pot_name" form:"name" query:"honey_pot_name"`
	HoneyPotEmail string `json:"honey_pot_email" form:"email" query:"honey_pot_email"`
	ReferTo       string `json:"refer_to"`
}

// validateFeedbackForm validates the feedback form.
// It checks if the honey pot fields are empty and returns an error if they are not.
// It also checks if the email and message fields are empty and returns an error if they are.
// If all validations pass, it returns nil.
func validateFeedbackForm(form feedbackForm) error {
	if err := validation.ValidateHoneypot(form.HoneyPotName, form.HoneyPotEmail); err != nil {
		return err
	}

	if err := validation.ValidateMessage(form.Message); err != nil {
		return err
	}
	if utf8.RuneCountInString(form.Message) > feedbackMessageLimit {
		return fmt.Errorf("feedback must be %d characters or fewer", feedbackMessageLimit)
	}
	if !validFeedbackCategory(form.Category) {
		return errors.New("select a feedback category")
	}

	return nil
}

func validFeedbackCategory(category string) bool {
	return category == "general" || category == "correction" || category == "technical" || category == "suggestion"
}

// presentFeedbackForm is a function that presents a feedback form to the user.
// It takes an echo.Context and a *pocketbase.PocketBase as parameters.
// It renders the feedback form using the components.FeedbackForm() function.
// If there is an error during rendering, it logs the error and returns a server fault error.
// Otherwise, it returns nil.
func presentFeedbackForm(c *core.RequestEvent, app *pocketbase.PocketBase, environment config.Environment) error {

	var buff bytes.Buffer

	err := components.FeedbackForm(feedbackFormView(c.Request.Header.Get("Referer"), environment)).Render(context.Background(), &buff)

	if err != nil {
		app.Logger().Error("Failed to render the feedback form", "error", err.Error())
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	return c.HTML(http.StatusOK, buff.String())
}

// processFeedbackForm processes the feedback form submitted by the user.
// It takes an echo.Context and a *pocketbase.PocketBase as parameters.
// The function binds the form data to the feedbackForm struct and validates it.
// If the form data fails to parse or validate, an error is logged and a server fault error is returned.
// If the form data is valid, it is saved using the saveFeedback function.
// If there is an error while saving the feedback, the feedback form is rendered again and a server fault error is returned.
// If the feedback is successfully saved, a success toast message is sent to the user.
// The function returns nil if there are no errors.
func processFeedbackForm(c *core.RequestEvent, app *pocketbase.PocketBase, environment config.Environment) error {
	postData := feedbackForm{
		ReferTo: c.Request.Header.Get("Referer"),
	}

	if err := c.BindBody(&postData); err != nil {
		app.Logger().Error("Failed to parse form data", "error_type", logging.ErrorType(err), "error", logging.Redact(err))
		utils.SendToastMessage("Failed to parse form", "error", true, c, "")
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	// The form can set the source page too, so reduce it after binding.
	postData.ReferTo = feedbackSourcePage(postData.ReferTo)

	if err := validateFeedbackForm(postData); err != nil {
		app.Logger().Error("Failed to validate form data", "error", err.Error())
		utils.SendToastMessage(err.Error(), "error", true, c, "")

		if errors.Is(err, errs.ErrHoneypotTriggered) {
			app.Logger().Error("Bot caught in honeypot", "error", err.Error())
		}

		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	if err := saveFeedback(app, c, postData); err != nil {

		app.Logger().Error("Failed to store the feedback", "error", err.Error())

		var buff bytes.Buffer

		err := components.FeedbackForm(feedbackFormView(postData.ReferTo, environment)).Render(context.Background(), &buff)

		if err != nil {
			app.Logger().Error("Failed to render the feedback form after form submission error", "error", err.Error())
			return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
		}

		utils.SendToastMessage("Failed to store the feedback", "error", false, c, "")

		return c.HTML(http.StatusOK, buff.String())
	}

	var buff bytes.Buffer
	if err := components.FeedbackReceived().Render(context.Background(), &buff); err != nil {
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	return c.HTML(http.StatusOK, buff.String())
}

// saveFeedback saves the feedback provided by the user.
// It takes the PocketBase app instance, the echo.Context c, and the postData feedbackForm as parameters.
// It returns an error if there is any issue with saving the feedback.
//
// The function first attempts to find the "feedbacks" collection in the database using the app.FindCollectionByNameOrId method.
// If the collection is not found, it logs an error and sends a toast message to the user indicating the issue.
// It then returns a server fault error using the utils.ServerFaultError function.
//
// Next, it creates a new record using the models.NewRecord method and the retrieved collection.
//
// It creates a new form using the forms.NewRecordUpsert method and the app instance and the created record.
//
// The function loads the data from the postData into the form using the form.LoadData method.
// If there is an error during the data loading process, it logs an error and returns the error.
//
// Finally, it submits the form using the form.Submit method and returns the result.
func saveFeedback(app *pocketbase.PocketBase, c *core.RequestEvent, postData feedbackForm) error {
	collection, err := app.FindCollectionByNameOrId(constants.CollectionFeedbacks)
	if err != nil {
		app.Logger().Error("Database table not found", "error", err.Error())
		utils.SendToastMessage("Database table not found", "error", true, c, "")
		return utils.ServerFaultError(c, utils.ServerFailure{Category: "server_fault", Cause: err})
	}

	r := core.NewRecord(collection)

	r.Set("email", postData.Email)
	r.Set("name", postData.Name)
	r.Set("message", postData.Message)
	r.Set("refer_to", postData.ReferTo)
	r.Set("category", postData.Category)

	err = app.Save(r)
	if err != nil {
		app.Logger().Error("Failed to process the feedback", "error", err.Error())
		return err
	}

	return nil
}

// RegisterHandlers registers the feedback handlers to the provided PocketBase application.
// It adds GET and POST routes for "/feedback" endpoint, which are responsible for presenting and processing feedback forms.
// The handlers use the given echo.Context and PocketBase app to handle the requests.
// The handlers also utilize the IsHtmxRequestMiddleware from the utils package.
// This function should be called before serving the application.
func RegisterHandlers(app *pocketbase.PocketBase, environment config.Environment) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/feedback", func(c *core.RequestEvent) error {
			return presentFeedbackForm(c, app, environment)
		}).BindFunc(utils.IsHtmxRequestMiddleware)

		se.Router.POST("/feedback", func(c *core.RequestEvent) error {
			return processFeedbackForm(c, app, environment)
		}).BindFunc(utils.IsHtmxRequestMiddleware)

		return se.Next()
	})
}

func feedbackFormView(referer string, environment config.Environment) components.FeedbackView {
	return components.FeedbackView{
		Context: feedbackContext(referer),
		Build:   string(environment) + " · " + buildinfo.Version,
	}
}

func feedbackContext(referer string) string {
	parsed, err := url.Parse(referer)
	if err != nil || parsed.Path != "/" {
		return "Current page"
	}

	return "Home"
}

// publicPageGroups are the route groups whose paths identify public pages.
var publicPageGroups = map[string]bool{"artists": true, "artworks": true, "pages": true, "tours": true}

// feedbackSourcePage reduces a page address to what a report may store. Query
// strings and fragments are dropped, and paths outside the public page groups
// keep only their first segment, because later segments can be private link
// tokens. A value that is not an absolute web address is dropped.
func feedbackSourcePage(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ""
	}

	origin := parsed.Scheme + "://" + parsed.Host
	page := parsed.EscapedPath()
	// Dot segments and encoded separators let a private path start with the name
	// of a public group.
	if strings.TrimSuffix(parsed.Path, "/") != strings.TrimSuffix(path.Clean("/"+parsed.Path), "/") ||
		strings.Contains(parsed.Path, `\`) || strings.Contains(strings.ToLower(page), "%2f") {
		return origin + "/"
	}
	group, _, nested := strings.Cut(strings.TrimPrefix(page, "/"), "/")
	if nested && !publicPageGroups[group] {
		page = "/" + group
	}

	return origin + page
}
