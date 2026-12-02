All nine native operations have independently authored fixtures. Their shared-tool reports retain `referenceUnavailable` because this package uses externally provisioned cookie and CSRF credentials, while the reference acquires its session through SSO and HTML CSRF extraction.

R13g supports form request encoding. The remaining limitation is the complete HTML-based session flow; these fixtures do not establish authentication equivalence or successful reference requests.
