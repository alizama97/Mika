package com.wangzan101.mika.chat.ui

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class WebSearchQueryTest {
    @Test fun joinsLinesIntoOneQuery() = assertEquals("uno dos tres", webSearchQuery("  uno\ndos\t tres \n"))

    @Test fun blankHasNoQuery() = assertNull(webSearchQuery(" \n "))

    @Test fun tooLongHasNoQuery() {
        assertEquals(300, webSearchQuery("a".repeat(300))?.length)
        assertNull(webSearchQuery("a".repeat(301)))
    }
}
