#!/bin/bash

# E2E Test Script for Movies API
# Usage: ./e2e-test.sh
# Prerequisites: curl, jq, bash
# Default service URL: http://127.0.0.1:8080

# Load environment variables from .env file if it exists
if [[ -f .env ]]; then
    export $(grep -v '^#' .env | xargs)
fi

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
TIMEOUT=10

# Test counters
TESTS_PASSED=0
TESTS_FAILED=0

# Utility functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1" >&2
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" >&2
    ((TESTS_PASSED++))
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
    ((TESTS_FAILED++))
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" >&2
}

# HTTP request wrapper with error handling
make_request() {
    local method=$1
    local url=$2
    local headers=$3
    local data=$4
    local expected_status=${5:-200}
    
    log_info "Making $method request to $url"
    
    # URL encode the URL path
    encoded_url=$(echo "$url" | sed 's/ /%20/g')
    
    # Build curl command array
    curl_args=(-s -w "\n%{http_code}" -X "$method")
    
    if [[ -n "$data" ]]; then
        curl_args+=(-H "Content-Type: application/json")
    fi
    
    if [[ -n "$headers" ]]; then
        if [[ "$headers" == *"-H"* ]]; then
            header_value=$(echo "$headers" | sed "s/^-H '//" | sed "s/'$//")
            curl_args+=(-H "$header_value")
        fi
    fi
    
    if [[ -n "$data" ]]; then
        curl_args+=(-d "$data")
    fi
    
    curl_args+=(--connect-timeout $TIMEOUT "$BASE_URL$encoded_url")
    
    # Execute curl command
    response=$(curl "${curl_args[@]}" 2>/dev/null || echo -e "\n000")
    
    body=$(echo "$response" | sed '$d')
    status=$(echo "$response" | tail -n 1)
    
    if [[ "$status" == "000" ]]; then
        log_error "Request failed - service unreachable"
        return 1
    fi
    
    if [[ "$status" != "$expected_status" ]]; then
        log_error "Expected status $expected_status, got $status"
        log_error "Response body: $body"
        return 1
    fi
    
    echo "$body"
    return 0
}

# Stage 1: Environment and Health Check
stage1_env_health_check() {
    echo -e "\n${BLUE}=== STAGE 1: Environment & Health Check ===${NC}"
    
    log_info "Checking required environment variables..."
    
    if [[ -z "$AUTH_TOKEN" ]]; then
        log_error "AUTH_TOKEN environment variable is required"
        exit 1
    fi
    
    if [[ -z "$BOXOFFICE_URL" ]]; then
        log_warning "BOXOFFICE_URL not set, box office integration tests may fail"
    fi
    
    if [[ -z "$BOXOFFICE_API_KEY" ]]; then
        log_warning "BOXOFFICE_API_KEY not set, box office integration tests may fail"
    fi
    
    log_success "Environment variables check completed"
    
    # Health check
    log_info "Testing health check endpoint..."
    if make_request "GET" "/healthz" "" "" 200 >/dev/null; then
        log_success "Health check passed"
    else
        log_error "Health check failed"
        exit 1
    fi
}

# Stage 2: Basic CRUD Operations
stage2_basic_crud() {
    echo -e "\n${BLUE}=== STAGE 2: Basic CRUD Operations ===${NC}"
    
    log_info "Creating movie 'Test Movie 1'..."
    movie1_data='{
        "title": "Test Movie 1",
        "releaseDate": "2023-01-15",
        "genre": "Action",
        "distributor": "Test Studios",
        "budget": 50000000,
        "mpaRating": "PG-13"
    }'
    
    if response=$(make_request "POST" "/movies" "-H 'Authorization: Bearer $AUTH_TOKEN'" "$movie1_data" 201) 2>/dev/null; then
        movie1_id=$(echo "$response" | jq -r '.id')
        if [[ "$movie1_id" != "null" && -n "$movie1_id" ]]; then
            log_success "Movie created successfully with ID: $movie1_id"
        else
            log_error "Failed to get movie ID from response"
        fi
    else
        log_error "Movie creation failed"
    fi
    
    log_info "Creating movie 'Inception'..."
    movie2_data='{
        "title": "Inception",
        "releaseDate": "2010-07-16",
        "genre": "Sci-Fi",
        "distributor": "Warner Bros. Pictures",
        "budget": 160000000,
        "mpaRating": "PG-13"
    }'
    
    if response=$(make_request "POST" "/movies" "-H 'Authorization: Bearer $AUTH_TOKEN'" "$movie2_data" 201) 2>/dev/null; then
        movie2_id=$(echo "$response" | jq -r '.id')
        if [[ "$movie2_id" != "null" && -n "$movie2_id" ]]; then
            log_success "Movie 'Inception' created successfully with ID: $movie2_id"
        else
            log_error "Failed to get movie ID from response"
        fi
    else
        log_error "Movie creation failed"
    fi
    
    # Test movie listing
    log_info "Testing movie listing..."
    if response=$(make_request "GET" "/movies" "" "" 200); then
        items=$(echo "$response" | jq -r '.items | length')
        if [[ "$items" -ge 2 ]]; then
            log_success "Movie listing returned $items movies"
        else
            log_error "Expected at least 2 movies, got $items"
        fi
    else
        log_error "Failed to list movies"
    fi
}

# Stage 3: Rating System
stage3_rating_system() {
    echo -e "\n${BLUE}=== STAGE 3: Rating System ===${NC}"
    
    log_info "Submitting new rating for 'Test Movie 1'..."
    rating_data='{"rating": 4.5}'
    
    if response=$(make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user123'" "$rating_data" 201) 2>/dev/null; then
        rater_id=$(echo "$response" | jq -r '.raterId')
        rating_value=$(echo "$response" | jq -r '.rating')
        if [[ "$rater_id" == "user123" && "$rating_value" == "4.5" ]]; then
            log_success "New rating submitted successfully (201)"
        else
            log_error "Rating response incorrect"
        fi
    elif response=$(make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user123'" "$rating_data" 200) 2>/dev/null; then
        log_success "Rating upserted successfully (200)"
    else
        log_error "Failed to submit rating"
    fi
    
    log_info "Updating existing rating for 'Test Movie 1'..."
    updated_rating_data='{"rating": 3.5}'
    
    if response=$(make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user123'" "$updated_rating_data" 200); then
        rating_value=$(echo "$response" | jq -r '.rating')
        if [[ "$rating_value" == "3.5" ]]; then
            log_success "Rating updated successfully (Upsert semantics working)"
        else
            log_error "Rating update failed"
        fi
    else
        log_error "Failed to update rating"
    fi
    
    log_info "Adding rating from different user..."
    if response=$(make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user456'" '{"rating": 4.0}' 201) 2>/dev/null; then
        log_success "Second rating added successfully (201)"
    elif response=$(make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user456'" '{"rating": 4.0}' 200) 2>/dev/null; then
        log_success "Second rating upserted successfully (200)"
    else
        log_error "Failed to add second rating"
    fi
    
    log_info "Testing rating aggregation for 'Test Movie 1'..."
    if response=$(make_request "GET" "/movies/Test Movie 1/rating" "" "" 200); then
        average=$(echo "$response" | jq -r '.average')
        count=$(echo "$response" | jq -r '.count')
        
        if [[ "$count" == "2" ]]; then
            log_success "Rating count is correct: $count"
            if [[ "$average" =~ ^[0-9]+\.[0-9]$ ]]; then
                log_success "Average rating format is correct: $average"
            else
                log_error "Average rating should have 1 decimal place, got: $average"
            fi
        else
            log_error "Expected count 2, got $count"
        fi
    else
        log_error "Failed to get rating aggregation"
    fi
}

# Stage 4: Search and Pagination
stage4_search_pagination() {
    echo -e "\n${BLUE}=== STAGE 4: Search and Pagination ===${NC}"
    
    log_info "Testing keyword search with 'q=Test'..."
    if response=$(make_request "GET" "/movies?q=Test" "" "" 200); then
        items=$(echo "$response" | jq -r '.items | length')
        if [[ "$items" -ge 1 ]]; then
            log_success "Keyword search returned $items results"
        else
            log_warning "Keyword search returned no results"
        fi
    else
        log_error "Keyword search failed"
    fi
    
    log_info "Testing year filter with 'year=2010'..."
    if response=$(make_request "GET" "/movies?year=2010" "" "" 200); then
        items=$(echo "$response" | jq -r '.items | length')
        if [[ "$items" -ge 1 ]]; then
            log_success "Year filter returned $items results"
        else
            log_warning "Year filter returned no results"
        fi
    else
        log_error "Year filter failed"
    fi
    
    log_info "Testing genre filter with 'genre=Sci-Fi'..."
    if response=$(make_request "GET" "/movies?genre=Sci-Fi" "" "" 200); then
        items=$(echo "$response" | jq -r '.items | length')
        if [[ "$items" -ge 1 ]]; then
            log_success "Genre filter returned $items results"
        else
            log_warning "Genre filter returned no results"
        fi
    else
        log_error "Genre filter failed"
    fi
    
    log_info "Testing pagination with limit=1..."
    if response=$(make_request "GET" "/movies?limit=1" "" "" 200); then
        items=$(echo "$response" | jq -r '.items | length')
        next_cursor=$(echo "$response" | jq -r '.nextCursor')
        
        if [[ "$items" == "1" ]]; then
            log_success "Limit parameter working correctly"
            if [[ "$next_cursor" != "null" && -n "$next_cursor" ]]; then
                log_success "Next cursor provided: $next_cursor"
            else
                log_info "No next cursor (end of results)"
            fi
        else
            log_error "Expected 1 item with limit=1, got $items"
        fi
    else
        log_error "Pagination test failed"
    fi
}

# Stage 5: Authentication and Permissions
stage5_auth_permissions() {
    echo -e "\n${BLUE}=== STAGE 5: Authentication and Permissions ===${NC}"
    
    log_info "Testing movie creation without Bearer token (expecting 401)..."
    if make_request "POST" "/movies" "" '{"title":"Test Auth","releaseDate":"2023-01-01"}' 401 >/dev/null; then
        log_success "Correctly returned 401 for missing Bearer token"
    else
        log_error "Should return 401 for missing Bearer token"
    fi
    
    log_info "Testing movie creation with invalid Bearer token..."
    if make_request "POST" "/movies" "-H 'Authorization: Bearer invalid_token'" '{"title":"Test Auth","releaseDate":"2023-01-01"}' 401 >/dev/null; then
        log_success "Correctly returned 401 for invalid Bearer token"
    else
        log_error "Should return 401 for invalid Bearer token"
    fi
    
    log_info "Testing rating submission without X-Rater-Id (expecting 401)..."
    if make_request "POST" "/movies/Test Movie 1/ratings" "" '{"rating":4.0}' 401 >/dev/null; then
        log_success "Correctly returned 401 for missing X-Rater-Id"
    else
        log_error "Should return 401 for missing X-Rater-Id"
    fi
}

# Stage 6: Error Handling and Edge Cases
stage6_error_handling() {
    echo -e "\n${BLUE}=== STAGE 6: Error Handling and Edge Cases ===${NC}"
    
    log_info "Testing rating aggregation for non-existent movie (expecting 404)..."
    if make_request "GET" "/movies/NonExistentMovie/rating" "" "" 404 >/dev/null; then
        log_success "Correctly returned 404 for non-existent movie rating"
    else
        log_error "Should return 404 for non-existent movie rating"
    fi
    
    log_info "Testing rating submission for non-existent movie (expecting 404)..."
    if make_request "POST" "/movies/NonExistentMovie/ratings" "-H 'X-Rater-Id: user123'" '{"rating":4.0}' 404 >/dev/null; then
        log_success "Correctly returned 404 for rating submission to non-existent movie"
    else
        log_error "Should return 404 for rating submission to non-existent movie"
    fi
    
    log_info "Testing invalid rating values (expecting 400)..."
    if make_request "POST" "/movies/Test Movie 1/ratings" "-H 'X-Rater-Id: user999'" '{"rating":6.0}' 400 >/dev/null; then
        log_success "Correctly returned 400 for invalid rating value"
    else
        log_error "Should return 400 for invalid rating value"
    fi
}

# Main execution
main() {
    echo -e "${GREEN}Starting E2E Tests for Movies API${NC}"
    echo -e "Target service: $BASE_URL"
    echo -e "Timeout: ${TIMEOUT}s\n"
    
    # Run all test stages
    stage1_env_health_check
    stage2_basic_crud
    stage3_rating_system
    stage4_search_pagination
    stage5_auth_permissions
    stage6_error_handling
    
    # Print summary
    echo -e "\n${BLUE}=== TEST SUMMARY ===${NC}"
    echo -e "Tests passed: ${GREEN}$TESTS_PASSED${NC}"
    echo -e "Tests failed: ${RED}$TESTS_FAILED${NC}"
    
    if [[ $TESTS_FAILED -eq 0 ]]; then
        echo -e "\n${GREEN}🎉 All tests passed!${NC}"
        exit 0
    else
        echo -e "\n${RED}❌ Some tests failed. Please check the logs above.${NC}"
        exit 1
    fi
}

# Check prerequisites
if ! command -v curl &> /dev/null; then
    echo -e "${RED}Error: curl is required but not installed.${NC}"
    exit 1
fi

if ! command -v jq &> /dev/null; then
    echo -e "${RED}Error: jq is required but not installed.${NC}"
    exit 1
fi

# Run main function
main "$@"
