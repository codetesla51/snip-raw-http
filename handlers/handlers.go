package handlers

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"example.com/mod/config"
	"example.com/mod/models"
	"github.com/codetesla51/raw-http/server"
)

var cfg *config.Config

func Init(c *config.Config) {
	cfg = c
}

// JSON response helper
func jsonResponse(status, statusMsg string, data interface{}) ([]byte, string) {
	body, _ := json.Marshal(data)
	return server.CreateResponseBytes(status, "application/json", statusMsg, body)
}

// Redirect helper
func redirect(location string) ([]byte, string) {
	resp := "HTTP/1.1 302 Found\r\n" +
		"Location: " + location + "\r\n" +
		"Content-Length: 0\r\n" +
		"\r\n"
	return []byte(resp), "302"
}

// ServeIndex serves the main page
func ServeIndex(req *server.Request) ([]byte, string) {
	return server.CreateResponseBytes("200", "text/html", "OK", []byte(indexHTML))
}

// CreateShortURL handles POST /api/shorten
func CreateShortURL(req *server.Request) ([]byte, string) {
	originalURL := strings.TrimSpace(req.Body["url"])
	customCode := strings.TrimSpace(req.Body["custom_code"])

	if originalURL == "" {
		return jsonResponse("400", "Bad Request", map[string]interface{}{
			"success": false,
			"error":   "URL is required",
		})
	}

	// Validate URL
	if !strings.HasPrefix(originalURL, "http://") && !strings.HasPrefix(originalURL, "https://") {
		originalURL = "https://" + originalURL
	}

	if _, err := url.ParseRequestURI(originalURL); err != nil {
		return jsonResponse("400", "Bad Request", map[string]interface{}{
			"success": false,
			"error":   "Invalid URL format",
		})
	}

	var shortURL *models.URL
	var err error

	if customCode != "" {
		// Validate custom code
		if len(customCode) < 3 || len(customCode) > 10 {
			return jsonResponse("400", "Bad Request", map[string]interface{}{
				"success": false,
				"error":   "Custom code must be 3-10 characters",
			})
		}
		shortURL, err = models.CreateURLWithCode(originalURL, customCode)
		if err == models.ErrCodeExists {
			return jsonResponse("409", "Conflict", map[string]interface{}{
				"success": false,
				"error":   "This custom code is already taken",
			})
		}
	} else {
		shortURL, err = models.CreateURL(originalURL)
	}

	if err != nil {
		return jsonResponse("500", "Internal Server Error", map[string]interface{}{
			"success": false,
			"error":   "Failed to create short URL",
		})
	}

	return jsonResponse("201", "Created", map[string]interface{}{
		"success":   true,
		"short_url": cfg.BaseURL + "/" + shortURL.ShortCode,
		"code":      shortURL.ShortCode,
		"original":  shortURL.OriginalURL,
	})
}

// RedirectToURL handles GET /:code
func RedirectToURL(req *server.Request) ([]byte, string) {
	code := req.PathParams["code"]

	url, err := models.GetURLByCode(code)
	if err != nil {
		return server.CreateResponseBytes("404", "text/html", "Not Found", []byte(notFoundHTML))
	}

	// Increment clicks asynchronously
	go models.IncrementClicks(code)

	return redirect(url.OriginalURL)
}

// GetURLInfo handles GET /api/info/:code
func GetURLInfo(req *server.Request) ([]byte, string) {
	code := req.PathParams["code"]

	url, err := models.GetURLByCode(code)
	if err != nil {
		return jsonResponse("404", "Not Found", map[string]interface{}{
			"success": false,
			"error":   "URL not found",
		})
	}

	return jsonResponse("200", "OK", map[string]interface{}{
		"success":    true,
		"code":       url.ShortCode,
		"original":   url.OriginalURL,
		"clicks":     url.Clicks,
		"created_at": url.CreatedAt,
		"short_url":  cfg.BaseURL + "/" + url.ShortCode,
	})
}

// GetStats handles GET /api/stats
func GetStats(req *server.Request) ([]byte, string) {
	totalURLs, totalClicks, err := models.GetStats()
	if err != nil {
		return jsonResponse("500", "Internal Server Error", map[string]interface{}{
			"success": false,
			"error":   "Failed to get stats",
		})
	}

	return jsonResponse("200", "OK", map[string]interface{}{
		"success":      true,
		"total_urls":   totalURLs,
		"total_clicks": totalClicks,
	})
}

// GetRecentURLs handles GET /api/recent
func GetRecentURLs(req *server.Request) ([]byte, string) {
	urls, err := models.GetRecentURLs(10)
	if err != nil {
		return jsonResponse("500", "Internal Server Error", map[string]interface{}{
			"success": false,
			"error":   "Failed to get recent URLs",
		})
	}

	// Build HTML for HTMX
	if urls == nil || len(urls) == 0 {
		return server.CreateResponseBytes("200", "text/html", "OK", []byte(`
			<tr>
				<td colspan="4" class="px-6 py-8 text-center text-slate-500">
					No URLs shortened yet. Create your first one above!
				</td>
			</tr>
		`))
	}

	var html strings.Builder
	for _, u := range urls {
		shortURL := cfg.BaseURL + "/" + u.ShortCode
		truncatedOriginal := u.OriginalURL
		if len(truncatedOriginal) > 50 {
			truncatedOriginal = truncatedOriginal[:50] + "..."
		}
		html.WriteString(fmt.Sprintf(`
			<tr class="border-b border-slate-100 hover:bg-slate-50 transition-colors">
				<td class="px-6 py-4">
					<a href="%s" target="_blank" class="text-blue-600 hover:text-blue-800 font-medium">%s</a>
				</td>
				<td class="px-6 py-4 text-slate-600 max-w-xs truncate" title="%s">%s</td>
				<td class="px-6 py-4 text-center">
					<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
						%d
					</span>
				</td>
				<td class="px-6 py-4">
					<button onclick="copyToClipboard('%s')" class="text-slate-400 hover:text-blue-600 transition-colors" title="Copy">
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z"></path>
						</svg>
					</button>
				</td>
			</tr>
		`, shortURL, u.ShortCode, u.OriginalURL, truncatedOriginal, u.Clicks, shortURL))
	}

	return server.CreateResponseBytes("200", "text/html", "OK", []byte(html.String()))
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Snip - URL Shortener</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://unpkg.com/htmx.org@1.9.10"></script>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
    <style>
        * { font-family: 'Inter', sans-serif; }
        .gradient-bg { background: linear-gradient(135deg, #3b82f6 0%, #1d4ed8 100%); }
    </style>
</head>
<body class="bg-slate-50 min-h-screen">
    <!-- Header -->
    <header class="gradient-bg">
        <div class="max-w-4xl mx-auto px-4 py-8 sm:py-16 text-center">
            <div class="flex items-center justify-center gap-3 mb-6">
                <svg class="w-10 h-10 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1"></path>
                </svg>
                <h1 class="text-3xl font-bold text-white">Snip</h1>
            </div>
            <p class="text-blue-100 text-lg mb-8">Fast, simple URL shortening</p>
            
            <!-- URL Form -->
            <div class="bg-white rounded-2xl shadow-xl p-6 max-w-2xl mx-auto">
                <form id="shorten-form" class="space-y-4">
                    <div>
                        <input type="url" id="url-input" name="url" required
                            class="w-full px-4 py-4 text-lg border border-slate-200 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-all outline-none"
                            placeholder="Paste your long URL here...">
                    </div>
                    <div class="flex flex-col sm:flex-row gap-3">
                        <div class="flex-1">
                            <input type="text" id="custom-code" name="custom_code" maxlength="10"
                                class="w-full px-4 py-3 border border-slate-200 rounded-xl focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-all outline-none"
                                placeholder="Custom code (optional)">
                        </div>
                        <button type="submit" id="submit-btn"
                            class="px-8 py-3 bg-blue-600 hover:bg-blue-700 text-white font-semibold rounded-xl transition-colors flex items-center justify-center gap-2">
                            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1"></path>
                            </svg>
                            Shorten
                        </button>
                    </div>
                </form>
                
                <!-- Result -->
                <div id="result" class="hidden mt-6 p-4 bg-slate-50 rounded-xl border border-slate-200">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-sm text-slate-500 mb-1">Your shortened URL</p>
                            <a id="short-url" href="#" target="_blank" class="text-xl font-semibold text-blue-600 hover:text-blue-800"></a>
                        </div>
                        <button onclick="copyResult()" class="p-3 bg-blue-600 hover:bg-blue-700 text-white rounded-xl transition-colors" title="Copy">
                            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z"></path>
                            </svg>
                        </button>
                    </div>
                </div>
                
                <!-- Error -->
                <div id="error" class="hidden mt-6 p-4 bg-red-50 border border-red-200 rounded-xl text-red-700"></div>
                
                <!-- Privacy Notice -->
                <p class="mt-4 text-xs text-slate-500">Note: All shortened URLs are publicly displayed in the recent links section below.</p>
            </div>
        </div>
    </header>

    <!-- Recent URLs -->
    <main class="max-w-4xl mx-auto px-4 py-8 sm:py-12">
        <div class="bg-white rounded-2xl shadow-lg overflow-hidden">
            <div class="px-4 sm:px-6 py-4 border-b border-slate-100 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2">
                <h2 class="text-lg font-semibold text-slate-800">Recent Links</h2>
                <div id="stats" hx-get="/api/stats" hx-trigger="load, urlCreated from:body" hx-swap="innerHTML" class="text-sm text-slate-500"></div>
            </div>
            <div class="overflow-x-auto">
            <table class="w-full min-w-[500px]">
                <thead class="bg-slate-50">
                    <tr>
                        <th class="px-6 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Short URL</th>
                        <th class="px-6 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Original</th>
                        <th class="px-6 py-3 text-center text-xs font-semibold text-slate-500 uppercase tracking-wider">Clicks</th>
                        <th class="px-6 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider w-16"></th>
                    </tr>
                </thead>
                <tbody id="url-list" hx-get="/api/recent" hx-trigger="load, urlCreated from:body" hx-swap="innerHTML">
                    <tr>
                        <td colspan="4" class="px-6 py-8 text-center text-slate-400">
                            <svg class="animate-spin h-6 w-6 mx-auto text-blue-500" fill="none" viewBox="0 0 24 24">
                                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                            </svg>
                        </td>
                    </tr>
                </tbody>
            </table>
            </div>
        </div>
    </main>

    <!-- Footer -->
    <footer class="text-center py-8 text-slate-400 text-sm">
        Built with raw-http • Fast & Simple
    </footer>

    <!-- Toast -->
    <div id="toast" class="fixed bottom-4 right-4 bg-slate-800 text-white px-4 py-2 rounded-lg shadow-lg transform translate-y-20 opacity-0 transition-all duration-300">
        Copied to clipboard!
    </div>

    <script>
        const form = document.getElementById('shorten-form');
        const resultDiv = document.getElementById('result');
        const errorDiv = document.getElementById('error');
        const shortUrlEl = document.getElementById('short-url');
        const submitBtn = document.getElementById('submit-btn');

        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            
            submitBtn.disabled = true;
            submitBtn.innerHTML = '<svg class="animate-spin h-5 w-5" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>';
            resultDiv.classList.add('hidden');
            errorDiv.classList.add('hidden');

            const formData = new FormData(form);
            const data = new URLSearchParams(formData);

            try {
                const res = await fetch('/api/shorten', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
                    body: data
                });

                const json = await res.json();

                if (json.success) {
                    shortUrlEl.href = json.short_url;
                    shortUrlEl.textContent = json.short_url;
                    resultDiv.classList.remove('hidden');
                    form.reset();
                    htmx.trigger(document.body, 'urlCreated');
                } else {
                    errorDiv.textContent = json.error;
                    errorDiv.classList.remove('hidden');
                }
            } catch (err) {
                errorDiv.textContent = 'Something went wrong. Please try again.';
                errorDiv.classList.remove('hidden');
            } finally {
                submitBtn.disabled = false;
                submitBtn.innerHTML = '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1"></path></svg> Shorten';
            }
        });

        function copyResult() {
            copyToClipboard(shortUrlEl.href);
        }

        function copyToClipboard(text) {
            navigator.clipboard.writeText(text);
            showToast();
        }

        function showToast() {
            const toast = document.getElementById('toast');
            toast.classList.remove('translate-y-20', 'opacity-0');
            setTimeout(() => {
                toast.classList.add('translate-y-20', 'opacity-0');
            }, 2000);
        }

        // Format stats response
        document.body.addEventListener('htmx:afterSwap', function(e) {
            if (e.detail.target.id === 'stats') {
                try {
                    const data = JSON.parse(e.detail.target.textContent);
                    if (data.success) {
                        e.detail.target.innerHTML = data.total_urls + ' links • ' + data.total_clicks + ' clicks';
                    }
                } catch {}
            }
        });
    </script>
</body>
</html>`

const notFoundHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>404 - Not Found</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
    <style>* { font-family: 'Inter', sans-serif; }</style>
</head>
<body class="bg-slate-50 min-h-screen flex items-center justify-center">
    <div class="text-center">
        <h1 class="text-6xl font-bold text-slate-300 mb-4">404</h1>
        <p class="text-xl text-slate-600 mb-8">This link doesn't exist or has expired</p>
        <a href="/" class="inline-flex items-center gap-2 px-6 py-3 bg-blue-600 hover:bg-blue-700 text-white font-semibold rounded-xl transition-colors">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path>
            </svg>
            Go Home
        </a>
    </div>
</body>
</html>`
